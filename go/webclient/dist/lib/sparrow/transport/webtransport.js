// The WebTransport binding (spec 4.5): WebTransport over HTTP/3 with a
// shared lane (header 0x00) and leased bidirectional streams (header 0x01).
// Each message is length-prefixed with a QUIC varint (wire.frame /
// wire.FrameDecoder). Stream resets carry a core status code (0-255); session
// close carries a core status code and a reason up to 1024 bytes.
import { MAX_WEBTRANSPORT_REASON, Status, truncateReason } from '../status.js';
import { ConnClosedError, } from '../transport.js';
import { DEFAULTS, FrameDecoder, FramingError, HEADER_LEASED, HEADER_SHARED_LANE, classifyStreamHeader, frame, } from '../wire.js';
function streamAbortReason(code) {
    const c = code >= 0 && code <= 255 ? code : Status.internal;
    const WTE = globalThis
        .WebTransportError;
    if (WTE) {
        try {
            return new WTE(`stream reset (${c})`, { streamErrorCode: c });
        }
        catch {
            // fallback to numeric code
        }
    }
    return c;
}
function extractStreamCode(err) {
    if (typeof err === 'number' && Number.isInteger(err) && err >= 0 && err <= 255)
        return err;
    if (err && typeof err === 'object') {
        const code = err.streamErrorCode;
        if (typeof code === 'number' && Number.isInteger(code) && code >= 0 && code <= 255)
            return code;
    }
    return undefined;
}
function isResetError(err) {
    if (typeof err === 'number')
        return true;
    if (err && typeof err === 'object') {
        if ('streamErrorCode' in err && err.streamErrorCode != null)
            return true;
        if (err.source === 'stream')
            return true;
    }
    return false;
}
class WTStream {
    conn;
    hdr;
    reader;
    writer;
    decoder;
    h;
    earlyMsgs = [];
    earlyErr;
    earlyClose;
    hdrPending;
    writeClosed = false;
    readClosed = false;
    resetFlag = false;
    notified = false;
    writeChain = Promise.resolve();
    onReadDone;
    markReadDone;
    constructor(conn, raw, hdr, opener, limit, initialBytes) {
        this.conn = conn;
        this.hdr = hdr;
        this.hdrPending = opener;
        this.decoder = new FrameDecoder(limit);
        this.reader = raw.readable.getReader();
        this.writer = raw.writable.getWriter();
        this.onReadDone = new Promise((r) => (this.markReadDone = r));
        if (initialBytes && initialBytes.length > 0) {
            this.feedChunk(initialBytes);
        }
        void this.readLoop();
    }
    get closed() {
        return this.writeClosed || this.resetFlag || this.notified;
    }
    get readFinished() {
        return this.onReadDone;
    }
    setReadLimit(n) {
        this.decoder.maxMessageSize = n;
    }
    start(h) {
        this.h = h;
        const msgs = this.earlyMsgs;
        this.earlyMsgs = [];
        for (const m of msgs)
            h.message(m);
        if (this.earlyErr) {
            const e = this.earlyErr;
            this.earlyErr = undefined;
            h.error(e);
        }
        if (this.earlyClose) {
            const c = this.earlyClose;
            this.earlyClose = undefined;
            this.notifyClose(c);
        }
    }
    send(msg) {
        if (this.writeClosed || this.resetFlag || this.notified || this.conn.closed) {
            throw new ConnClosedError();
        }
        const framed = frame(msg);
        let payload;
        if (this.hdrPending) {
            this.hdrPending = false;
            payload = new Uint8Array(1 + framed.length);
            payload[0] = this.hdr;
            payload.set(framed, 1);
        }
        else {
            payload = framed;
        }
        this.writeChain = this.writeChain
            .then(() => this.writer.write(payload))
            .catch((err) => {
            if (!this.writeClosed && !this.resetFlag) {
                this.writeClosed = true;
                const code = extractStreamCode(err) ?? Status.unavailable;
                this.notifyClose({ code, remote: isResetError(err), reset: isResetError(err) });
            }
        });
    }
    closeWrite() {
        if (this.writeClosed || this.resetFlag)
            return;
        this.writeClosed = true;
        const sendHdr = this.hdrPending;
        this.hdrPending = false;
        this.writeChain = this.writeChain
            .then(async () => {
            if (sendHdr)
                await this.writer.write(Uint8Array.of(this.hdr));
            await this.writer.close();
        })
            .catch(() => {
            // stream already closed or reset
        });
    }
    resetWrite(code) {
        if (this.writeClosed || this.resetFlag)
            return;
        this.writeClosed = true;
        this.resetFlag = true;
        this.hdrPending = false;
        void this.writer.abort(streamAbortReason(code)).catch(() => { });
    }
    reset(code) {
        const already = this.notified;
        this.resetWrite(code);
        this.readClosed = true;
        this.markReadDone();
        void this.reader.cancel(streamAbortReason(code)).catch(() => { });
        if (!already) {
            this.notifyClose({ code: code <= 31 ? code : Status.internal, remote: false, reset: true });
        }
    }
    deliverMessage(msg) {
        if (this.notified)
            return;
        if (this.h)
            this.h.message(msg);
        else
            this.earlyMsgs.push(msg);
    }
    deliverError(err) {
        if (this.notified)
            return;
        if (this.h)
            this.h.error(err);
        else
            this.earlyErr ??= err;
    }
    notifyClose(info) {
        if (this.notified)
            return;
        this.notified = true;
        if (this.h)
            this.h.close(info);
        else
            this.earlyClose = info;
    }
    feedChunk(chunk) {
        let msgs;
        try {
            msgs = this.decoder.push(chunk);
        }
        catch (e) {
            this.deliverError(e);
            return false;
        }
        for (const m of msgs)
            this.deliverMessage(m);
        if (this.decoder.error) {
            this.deliverError(this.decoder.error);
            return false;
        }
        return true;
    }
    async readLoop() {
        try {
            for (;;) {
                const { value, done } = await this.reader.read();
                if (done) {
                    this.readClosed = true;
                    this.markReadDone();
                    if (this.decoder.pending > 0) {
                        this.deliverError(new FramingError('stream ended mid-message'));
                        this.notifyClose({ code: Status.protocol_error, remote: true, reset: false });
                    }
                    else {
                        this.notifyClose({ code: Status.ok, remote: true, reset: false });
                    }
                    return;
                }
                if (value && value.length > 0 && !this.feedChunk(value)) {
                    this.readClosed = true;
                    this.markReadDone();
                    return;
                }
            }
        }
        catch (err) {
            this.readClosed = true;
            this.markReadDone();
            const reset = isResetError(err);
            const code = extractStreamCode(err) ?? Status.unavailable;
            this.notifyClose({ code, remote: true, reset });
        }
    }
}
class WTConn {
    wt;
    binding = 'webtransport';
    leases = true;
    h;
    streamHandler;
    limit = DEFAULTS.maxMessageSize;
    shared;
    sharedOpened = false;
    pendingStreams = [];
    trackedStreams = new Set();
    sendClosed = false;
    notified = false;
    earlySharedMsgs = [];
    earlySharedErr;
    earlyClose;
    role;
    lingerMs;
    headerTimeoutMs;
    constructor(wt, opts = {}) {
        this.wt = wt;
        this.role = opts.role ?? 'client';
        this.lingerMs = opts.lingerMs ?? 2000;
        this.headerTimeoutMs = opts.headerTimeoutMs ?? 10_000;
        if (opts.sharedStream) {
            this.attachShared(opts.sharedStream, true);
        }
        void this.acceptLoop();
        void this.watchClosed();
    }
    get closed() {
        return this.sendClosed || this.notified;
    }
    setReadLimit(n) {
        this.limit = n;
        this.shared?.setReadLimit(n);
        for (const s of this.trackedStreams)
            s.setReadLimit(n);
    }
    start(h) {
        this.h = h;
        if (this.shared) {
            const msgs = this.earlySharedMsgs;
            this.earlySharedMsgs = [];
            for (const m of msgs)
                h.message(m);
            if (this.earlySharedErr) {
                const e = this.earlySharedErr;
                this.earlySharedErr = undefined;
                h.error(e);
            }
        }
        else if (this.role === 'client') {
            // Open shared lane asynchronously if not pre-opened.
            void this.ensureClientShared();
        }
        if (this.earlyClose) {
            const c = this.earlyClose;
            this.earlyClose = undefined;
            this.finishConn(c);
        }
    }
    async ensureClientShared() {
        if (this.shared || this.closed)
            return;
        try {
            await this.wt.ready;
            if (this.shared || this.closed)
                return;
            const raw = await this.wt.createBidirectionalStream();
            if (this.shared || this.closed)
                return;
            this.attachShared(raw, true);
            for (const q of this.queuedClientWrites) {
                this.shared.send(q);
            }
            this.queuedClientWrites = [];
        }
        catch (e) {
            this.finishConn({ code: Status.unavailable, reason: e.message, remote: true });
        }
    }
    queuedClientWrites = [];
    attachShared(raw, opener, initial) {
        this.sharedOpened = true;
        const st = new WTStream(this, raw, HEADER_SHARED_LANE, opener, this.limit, initial);
        this.shared = st;
        st.start({
            message: (m) => {
                if (this.notified)
                    return;
                if (this.h)
                    this.h.message(m);
                else
                    this.earlySharedMsgs.push(m);
            },
            error: (e) => {
                if (this.notified)
                    return;
                if (this.h)
                    this.h.error(e);
                else
                    this.earlySharedErr ??= e;
            },
            close: (info) => {
                this.finishConn({ code: info.code, reason: info.reset ? 'shared lane reset' : 'shared lane closed', remote: info.remote });
            },
        });
    }
    send(msg) {
        if (this.sendClosed || this.notified)
            throw new ConnClosedError();
        if (!this.shared) {
            if (this.role === 'client') {
                this.queuedClientWrites.push(msg.slice());
                void this.ensureClientShared();
                return;
            }
            throw new ConnClosedError('webtransport: shared lane not opened yet');
        }
        this.shared.send(msg);
    }
    async openStream() {
        if (this.sendClosed || this.notified)
            throw new ConnClosedError();
        await this.wt.ready;
        if (this.sendClosed || this.notified)
            throw new ConnClosedError();
        const raw = await this.wt.createBidirectionalStream();
        const st = new WTStream(this, raw, HEADER_LEASED, true, this.limit);
        this.trackedStreams.add(st);
        return st;
    }
    onStream(handler) {
        this.streamHandler = handler;
        const pending = this.pendingStreams;
        this.pendingStreams = [];
        for (const s of pending)
            handler(s);
    }
    async close(code, reason) {
        const truncated = truncateReason(reason, MAX_WEBTRANSPORT_REASON);
        const closeCode = code >= 0 && code <= 31 ? code : Status.internal;
        if (!this.sendClosed) {
            this.sendClosed = true;
            if (this.shared && code !== Status.protocol_error) {
                this.shared.closeWrite();
                let t;
                await Promise.race([
                    this.shared.readFinished,
                    this.wt.closed.catch(() => { }),
                    new Promise((r) => (t = setTimeout(r, this.lingerMs))),
                ]);
                if (t)
                    clearTimeout(t);
            }
            try {
                this.wt.close({ closeCode, reason: truncated });
            }
            catch {
                // already closed
            }
        }
        this.finishConn({ code, reason: truncated, remote: false });
    }
    finishConn(info) {
        if (this.notified)
            return;
        this.notified = true;
        this.sendClosed = true;
        if (this.h)
            this.h.close(info);
        else
            this.earlyClose = info;
    }
    async watchClosed() {
        try {
            const info = await this.wt.closed;
            const code = typeof info?.closeCode === 'number' && info.closeCode <= 31 ? info.closeCode : Status.unavailable;
            this.finishConn({ code, reason: info?.reason ?? '', remote: !this.sendClosed });
        }
        catch (e) {
            this.finishConn({ code: Status.unavailable, reason: e?.message ?? 'connection closed', remote: !this.sendClosed });
        }
    }
    async acceptLoop() {
        try {
            await this.wt.ready;
            const reader = this.wt.incomingBidirectionalStreams.getReader();
            for (;;) {
                const { value, done } = await reader.read();
                if (done || this.notified)
                    return;
                if (value)
                    void this.classifyIncoming(value);
            }
        }
        catch {
            // session closed
        }
    }
    async classifyIncoming(raw) {
        const reader = raw.readable.getReader();
        let timer;
        try {
            let firstChunk;
            while (!firstChunk || firstChunk.length === 0) {
                const res = await Promise.race([
                    reader.read(),
                    new Promise((_, rej) => {
                        timer = setTimeout(() => rej(new Error('stream header timeout')), this.headerTimeoutMs);
                    }),
                ]);
                if (timer) {
                    clearTimeout(timer);
                    timer = undefined;
                }
                if (res.done) {
                    reader.releaseLock();
                    void raw.writable.getWriter().abort(streamAbortReason(Status.protocol_error)).catch(() => { });
                    return;
                }
                firstChunk = res.value;
            }
            const hdr = firstChunk[0];
            const rest = firstChunk.subarray(1);
            reader.releaseLock();
            const peerRole = this.role === 'client' ? 'server' : 'client';
            const kind = classifyStreamHeader(hdr, peerRole, this.sharedOpened);
            if (kind === 'protocol_error' || kind === 'profile_reserved') {
                void this.close(Status.protocol_error, `invalid stream header 0x${hdr.toString(16)}`);
                return;
            }
            if (kind === 'shared_lane') {
                this.attachShared(raw, false, rest);
                return;
            }
            const st = new WTStream(this, raw, HEADER_LEASED, false, this.limit, rest);
            this.trackedStreams.add(st);
            if (this.streamHandler)
                this.streamHandler(st);
            else
                this.pendingStreams.push(st);
        }
        catch {
            if (timer)
                clearTimeout(timer);
            try {
                reader.releaseLock();
            }
            catch {
                // ignore
            }
            void raw.writable.getWriter().abort(streamAbortReason(Status.protocol_error)).catch(() => { });
        }
    }
}
/** Wraps an already-established WebTransport session as a Sparrow Conn. */
export function webTransportConn(wt, opts = {}) {
    return new WTConn(wt, opts);
}
/** Opens a WebTransport session to url, awaits ready + the shared lane, and returns its Conn. */
export async function connectWebTransport(url, opts = {}) {
    const Ctor = opts.WebTransport ?? globalThis.WebTransport;
    if (!Ctor)
        throw new Error('webtransport: no WebTransport implementation; pass opts.WebTransport');
    if (opts.signal?.aborted)
        throw new Error('webtransport: aborted');
    const wtOpts = {};
    if (opts.serverCertificateHashes?.length) {
        wtOpts.serverCertificateHashes = opts.serverCertificateHashes.map((value) => ({
            algorithm: 'sha-256',
            value,
        }));
    }
    const wt = new Ctor(url, wtOpts);
    const timeoutMs = opts.timeoutMs ?? 10_000;
    let timer;
    let onAbort;
    try {
        const sharedStream = await Promise.race([
            (async () => {
                await wt.ready;
                return wt.createBidirectionalStream();
            })(),
            new Promise((_, reject) => {
                timer = setTimeout(() => reject(new Error('webtransport: open timed out')), timeoutMs);
                if (opts.signal) {
                    onAbort = () => reject(new Error('webtransport: aborted'));
                    opts.signal.addEventListener('abort', onAbort, { once: true });
                }
            }),
        ]);
        return new WTConn(wt, {
            role: 'client',
            lingerMs: opts.lingerMs,
            headerTimeoutMs: opts.headerTimeoutMs,
            sharedStream,
        });
    }
    catch (err) {
        try {
            wt.close({ closeCode: Status.unavailable, reason: 'connect failed' });
        }
        catch {
            // ignore
        }
        throw err;
    }
    finally {
        if (timer)
            clearTimeout(timer);
        if (onAbort && opts.signal)
            opts.signal.removeEventListener('abort', onAbort);
    }
}
//# sourceMappingURL=webtransport.js.map