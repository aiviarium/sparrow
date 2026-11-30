// The pipe binding (spec 4.7): one ordered byte stream, such as a child
// process's standard input and output. There is a shared lane and nothing
// else; each message is preceded by its length as a QUIC varint, with no
// stream header. The side that speaks first with Hello is the client: a
// started process is the client, on its standard input and output. Closing
// the byte stream ends the session; status and reason travel only in GoAway.
// Standard error is not part of the protocol.
//
// Node only (node:child_process, node:stream).
import { spawn as nodeSpawn } from 'node:child_process';
import { Status } from '../status.js';
import { ConnClosedError } from '../transport.js';
import { DEFAULTS, FrameDecoder, frame } from '../wire.js';
class PipeConn {
    r;
    w;
    opts;
    binding = 'pipe';
    h;
    fd = new FrameDecoder(DEFAULTS.maxMessageSize);
    sendClosed = false;
    notified = false;
    readEnded = false;
    failed = false;
    onReadEnd;
    markReadEnd;
    constructor(r, w, opts) {
        this.r = r;
        this.w = w;
        this.opts = opts;
        this.onReadEnd = new Promise((res) => (this.markReadEnd = res));
        w.on('error', () => this.finish(true, 'write failed'));
    }
    get closed() {
        return this.sendClosed || this.notified;
    }
    start(h) {
        this.h = h;
        this.r.on('data', (chunk) => {
            if (this.failed || this.notified)
                return;
            let msgs;
            try {
                msgs = this.fd.push(new Uint8Array(chunk.buffer, chunk.byteOffset, chunk.byteLength).slice());
            }
            catch (e) {
                this.failed = true;
                h.error(e);
                return;
            }
            for (const m of msgs) {
                if (this.notified)
                    return;
                h.message(m);
            }
            if (this.fd.error && !this.failed && !this.notified) {
                this.failed = true;
                h.error(this.fd.error);
            }
        });
        const ended = () => {
            if (this.readEnded)
                return;
            this.readEnded = true;
            this.markReadEnd();
            this.finish(true, 'pipe closed by the peer');
        };
        this.r.on('end', ended);
        this.r.on('close', ended);
        this.r.on('error', ended);
    }
    setReadLimit(n) {
        this.fd.maxMessageSize = n;
    }
    send(msg) {
        if (this.sendClosed || this.notified)
            throw new ConnClosedError();
        this.w.write(frame(msg));
    }
    finish(remote, reason) {
        if (this.notified)
            return;
        this.notified = true;
        this.opts.onEnd?.();
        this.h?.close({ code: Status.unavailable, reason, remote });
    }
    async close(code, reason) {
        if (!this.sendClosed) {
            this.sendClosed = true;
            // Finish this side's direction once what was written is flushed; a
            // peer that reads nothing cannot hold it past the linger.
            // When the peer has already gone (its direction ended), nothing waits for the flush.
            let t;
            await new Promise((res) => {
                try {
                    this.w.end(() => res());
                }
                catch {
                    res();
                }
                if (this.readEnded)
                    res();
                else
                    t = setTimeout(res, this.opts.lingerMs ?? 2000);
            });
            clearTimeout(t);
            if (code !== Status.protocol_error && !this.readEnded) {
                let t;
                await Promise.race([this.onReadEnd, new Promise((res) => (t = setTimeout(res, this.opts.lingerMs ?? 2000)))]);
                if (t)
                    clearTimeout(t);
            }
            if (this.opts.destroyOnClose !== false)
                this.r.destroy();
        }
        if (!this.notified) {
            this.notified = true;
            this.opts.onEnd?.();
            this.h?.close({ code, reason, remote: false });
        }
    }
}
/** A pipe connection reading from r and writing to w (for example a child's stdout and stdin). */
export function pipeConn(r, w, opts = {}) {
    return new PipeConn(r, w, opts);
}
/**
 * The pipe connection on this process's standard input and output, for a
 * process whose parent speaks Sparrow to it: the started process is the
 * Sparrow client (4.7). Nothing else may write to standard output afterwards
 * (log to standard error).
 */
export function stdio(opts = {}) {
    return new PipeConn(process.stdin, process.stdout, opts);
}
/**
 * Starts a process with a pipe connection on its standard input and output.
 * The returned connection is the starting side's end: the Sparrow server
 * (4.7). Standard error is inherited unless opts.stdio says otherwise. Once
 * the connection has ended (closed, or the child closed its output or died),
 * a child that has not exited killAfterMs later is killed; exited resolves
 * with its exit code or signal.
 */
export function spawn(cmd, args = [], opts = {}) {
    const { lingerMs, destroyOnClose, onEnd, killAfterMs, ...spawnOpts } = opts;
    const child = nodeSpawn(cmd, args, { stdio: ['pipe', 'pipe', 'inherit'], ...spawnOpts });
    if (!child.stdout || !child.stdin)
        throw new Error('pipe: the child has no standard input or output pipe');
    let killTimer;
    const exited = new Promise((res) => {
        child.once('exit', (code, signal) => {
            clearTimeout(killTimer);
            res({ code, signal });
        });
        child.once('error', () => {
            clearTimeout(killTimer);
            res({ code: child.exitCode, signal: child.signalCode });
        });
    });
    const reap = () => {
        onEnd?.();
        if (child.exitCode !== null || child.signalCode !== null)
            return;
        killTimer = setTimeout(() => child.kill('SIGKILL'), killAfterMs ?? 5000);
    };
    return { conn: new PipeConn(child.stdout, child.stdin, { lingerMs, destroyOnClose, onEnd: reap }), child, exited };
}
//# sourceMappingURL=pipe.js.map