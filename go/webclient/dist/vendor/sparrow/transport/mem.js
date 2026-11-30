// An in-memory binding for tests: two connected Conns with a shared lane
// (memPair) or with leased streams (memLeasedPair). Messages are delivered
// asynchronously and in order; close carries its status code and reason to the
// peer, like a WebSocket close frame.
import { Status } from '../status.js';
import { ConnClosedError, } from '../transport.js';
import { DEFAULTS, TooLargeError } from '../wire.js';
class MemConn {
    linger;
    binding = 'mem';
    peer;
    h;
    early = [];
    limit = DEFAULTS.maxMessageSize;
    ended = false;
    notified = false;
    sendClosed = false;
    onClosed;
    markClosed;
    /** Every message this side sent, for tests. */
    sent = [];
    /** Set to drop instead of deliver (a broken network). */
    drop = false;
    constructor(linger) {
        this.linger = linger;
        this.onClosed = new Promise((r) => (this.markClosed = r));
    }
    get closed() {
        return this.sendClosed || this.notified;
    }
    start(h) {
        this.h = h;
        const e = this.early;
        this.early = [];
        for (const f of e)
            f();
    }
    run(f) {
        if (this.h)
            queueMicrotask(f);
        else
            this.early.push(f);
    }
    setReadLimit(n) {
        this.limit = n;
    }
    send(msg) {
        if (this.sendClosed || this.notified)
            throw new ConnClosedError();
        const b = msg.slice();
        this.sent.push(b);
        if (this.drop)
            return;
        this.peer.receive(b);
    }
    receive(b) {
        this.run(() => {
            if (this.ended || this.notified)
                return;
            if (b.length > this.limit) {
                this.h.error(new TooLargeError(b.length, this.limit));
                return;
            }
            this.h.message(b);
        });
    }
    peerFinished(info) {
        this.run(() => {
            this.ended = true;
            this.notify(info);
        });
    }
    notify(info) {
        if (this.notified)
            return;
        this.notified = true;
        this.markClosed();
        this.h?.close(info);
    }
    async close(code, reason) {
        if (!this.sendClosed) {
            this.sendClosed = true;
            this.peer.peerFinished({ code, reason, remote: true });
            if (code !== Status.protocol_error && !this.ended) {
                await Promise.race([this.onClosed, new Promise((r) => setTimeout(r, this.linger))]);
            }
        }
        this.ended = true;
        this.notify({ code, reason, remote: false });
    }
    /** Simulates the network vanishing: both sides see the connection end. */
    kill() {
        this.peer.peerFinished({ code: Status.unavailable, reason: 'connection lost', remote: true });
        this.peerFinished({ code: Status.unavailable, reason: 'connection lost', remote: true });
    }
}
/** Returns two connected in-memory connections: [client side, server side]. */
export function memPair(opts = {}) {
    const a = new MemConn(opts.lingerMs ?? 200);
    const b = new MemConn(opts.lingerMs ?? 200);
    a.peer = b;
    b.peer = a;
    return [a, b];
}
class MemStream {
    conn;
    peer;
    h;
    early = [];
    limit = DEFAULTS.maxMessageSize;
    writeClosed = false;
    readClosed = false;
    notified = false;
    drop = false;
    constructor(conn) {
        this.conn = conn;
    }
    get closed() {
        return this.writeClosed || this.notified;
    }
    setReadLimit(n) {
        this.limit = n;
    }
    start(h) {
        this.h = h;
        const e = this.early;
        this.early = [];
        for (const f of e)
            f();
    }
    run(f) {
        if (this.h)
            queueMicrotask(f);
        else
            this.early.push(f);
    }
    send(msg) {
        if (this.writeClosed || this.notified || this.conn.closed)
            throw new ConnClosedError();
        const b = msg.slice();
        if (this.drop)
            return;
        this.peer.receive(b);
    }
    receive(b) {
        this.run(() => {
            if (this.readClosed || this.notified)
                return;
            if (b.length > this.limit) {
                this.h.error(new TooLargeError(b.length, this.limit));
                return;
            }
            this.h.message(b);
        });
    }
    closeWrite() {
        if (this.writeClosed)
            return;
        this.writeClosed = true;
        this.peer.peerFinished({ code: Status.ok, remote: true, reset: false });
    }
    resetWrite(code) {
        if (this.writeClosed)
            return;
        this.writeClosed = true;
        this.peer.peerFinished({ code: code <= 31 ? code : Status.internal, remote: true, reset: true });
    }
    reset(code) {
        const c = code <= 31 ? code : Status.internal;
        const already = this.notified;
        this.writeClosed = true;
        this.readClosed = true;
        this.peer.peerFinished({ code: c, remote: true, reset: true });
        if (!already)
            this.notify({ code: c, remote: false, reset: true });
    }
    peerFinished(info) {
        this.run(() => {
            this.readClosed = true;
            this.notify(info);
        });
    }
    forceClose(code) {
        this.writeClosed = true;
        this.readClosed = true;
        this.notify({ code, remote: false, reset: false });
    }
    notify(info) {
        if (this.notified)
            return;
        this.notified = true;
        this.h?.close(info);
    }
}
class MemLeasedConn extends MemConn {
    binding = 'mem';
    leases = true;
    streamHandler;
    pendingStreams = [];
    streamLimit = DEFAULTS.maxMessageSize;
    streams = new Set();
    setReadLimit(n) {
        super.setReadLimit(n);
        this.streamLimit = n;
        for (const s of this.streams)
            s.setReadLimit(n);
    }
    async openStream() {
        if (this.closed)
            throw new ConnClosedError();
        const a = new MemStream(this);
        const b = new MemStream(this.peer);
        a.peer = b;
        b.peer = a;
        a.setReadLimit(this.streamLimit);
        b.setReadLimit(this.peer.streamLimit);
        this.streams.add(a);
        this.peer.streams.add(b);
        queueMicrotask(() => this.peer.deliverStream(b));
        return a;
    }
    onStream(handler) {
        this.streamHandler = handler;
        const p = this.pendingStreams;
        this.pendingStreams = [];
        for (const s of p)
            handler(s);
    }
    deliverStream(s) {
        if (this.closed) {
            s.forceClose(Status.unavailable);
            return;
        }
        if (this.streamHandler)
            this.streamHandler(s);
        else
            this.pendingStreams.push(s);
    }
    async close(code, reason) {
        await super.close(code, reason);
        for (const s of this.streams)
            s.forceClose(code);
    }
    kill() {
        super.kill();
        for (const s of this.streams)
            s.peerFinished({ code: Status.unavailable, remote: true, reset: true });
        for (const s of this.peer.streams)
            s.peerFinished({ code: Status.unavailable, remote: true, reset: true });
    }
}
/** Returns two connected in-memory connections supporting leased streams: [client side, server side]. */
export function memLeasedPair(opts = {}) {
    const a = new MemLeasedConn(opts.lingerMs ?? 200);
    const b = new MemLeasedConn(opts.lingerMs ?? 200);
    a.peer = b;
    b.peer = a;
    return [a, b];
}
//# sourceMappingURL=mem.js.map