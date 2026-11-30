// The WebSocket binding (spec 4.6): subprotocol sparrow.v1, one binary
// WebSocket message per Sparrow message (no length prefix, no stream
// header), shared lane only. The close frame carries 1000 for ok, otherwise
// 4000 + the core status code, and a reason of at most 123 bytes.
//
// Works with the browser WebSocket API, Node's global WebSocket (Node 22+),
// and server-side sockets of the `ws` package (which expose the same
// addEventListener/send/close interface).
import { MAX_WEBSOCKET_REASON, Status, fromWebSocketCloseCode, truncateReason, webSocketCloseCode } from '../status.js';
import { ConnClosedError } from '../transport.js';
import { DEFAULTS, FramingError, TooLargeError } from '../wire.js';
/** The subprotocol a client offers and a server selects. */
export const SUBPROTOCOL = 'sparrow.v1';
class WebSocketConn {
    ws;
    opts;
    binding = 'websocket';
    h;
    limit = DEFAULTS.maxMessageSize;
    sendClosed = false;
    notified = false;
    early = [];
    earlyClose;
    onClosedEv;
    markClosed;
    constructor(ws, opts) {
        this.ws = ws;
        this.opts = opts;
        this.onClosedEv = new Promise((r) => (this.markClosed = r));
        ws.binaryType = 'arraybuffer';
        ws.addEventListener('message', (ev) => this.onData(ev.data));
        ws.addEventListener('close', (ev) => {
            this.markClosed();
            const code = fromWebSocketCloseCode(ev.code) ?? Status.unavailable;
            if (!this.h) {
                this.earlyClose = { code, reason: ev.reason };
                return;
            }
            this.finish(code, ev.reason ?? '', !this.sendClosed);
        });
        ws.addEventListener('error', () => {
            /* a close event follows */
        });
    }
    get closed() {
        return this.sendClosed || this.notified;
    }
    onData(d) {
        if (this.notified)
            return;
        let b;
        if (d instanceof ArrayBuffer)
            b = new Uint8Array(d);
        else if (ArrayBuffer.isView(d))
            b = new Uint8Array(d.buffer, d.byteOffset, d.byteLength).slice();
        else if (Array.isArray(d)) {
            // ws 'fragments' binary type
            const parts = d;
            const n = parts.reduce((a, p) => a + p.length, 0);
            b = new Uint8Array(n);
            let off = 0;
            for (const p of parts) {
                b.set(p, off);
                off += p.length;
            }
        }
        else {
            this.deliverError(new FramingError('a text WebSocket message (Sparrow uses binary messages only)'));
            return;
        }
        if (!this.h) {
            this.early.push(b);
            return;
        }
        if (b.length > this.limit) {
            this.deliverError(new TooLargeError(b.length, this.limit));
            return;
        }
        if (b.length === 0) {
            this.deliverError(new FramingError('an empty WebSocket message'));
            return;
        }
        this.h.message(b);
    }
    deliverError(e) {
        this.h?.error(e);
    }
    start(h) {
        this.h = h;
        const e = this.early;
        this.early = [];
        for (const b of e)
            this.onData(b);
        if (this.earlyClose)
            this.finish(this.earlyClose.code, this.earlyClose.reason, true);
    }
    setReadLimit(n) {
        this.limit = n;
    }
    send(msg) {
        if (this.sendClosed || this.notified || this.ws.readyState !== 1)
            throw new ConnClosedError();
        this.ws.send(msg);
    }
    finish(code, reason, remote) {
        if (this.notified)
            return;
        this.notified = true;
        this.h?.close({ code, reason, remote });
    }
    async close(code, reason) {
        if (!this.sendClosed) {
            this.sendClosed = true;
            try {
                this.ws.close(webSocketCloseCode(code <= 31 ? code : Status.internal), truncateReason(reason, MAX_WEBSOCKET_REASON));
            }
            catch {
                // already closing
            }
            let t;
            await Promise.race([this.onClosedEv, new Promise((r) => (t = setTimeout(r, this.opts.lingerMs ?? 2000)))]);
            if (t)
                clearTimeout(t);
        }
        this.finish(code, reason, false);
    }
}
/** A connection on an open WebSocket (client or server side). */
export function webSocketConn(ws, opts = {}) {
    return new WebSocketConn(ws, opts);
}
/** Opens a WebSocket with subprotocol sparrow.v1 and returns its connection once open. */
export function connectWebSocket(url, opts = {}) {
    const Ctor = opts.WebSocket ?? globalThis.WebSocket;
    if (!Ctor)
        return Promise.reject(new Error('websocket: no WebSocket implementation; pass opts.WebSocket'));
    return new Promise((resolve, reject) => {
        const ws = new Ctor(url, [SUBPROTOCOL]);
        ws.binaryType = 'arraybuffer';
        const conn = new WebSocketConn(ws, opts);
        let done = false;
        const t = setTimeout(() => fail(new Error('websocket: open timed out')), opts.timeoutMs ?? 10_000);
        const fail = (e) => {
            if (done)
                return;
            done = true;
            clearTimeout(t);
            try {
                ws.close();
            }
            catch {
                // ignore
            }
            reject(e);
        };
        opts.signal?.addEventListener('abort', () => fail(new Error('websocket: aborted')), { once: true });
        ws.addEventListener('open', () => {
            if (done)
                return;
            if (ws.protocol !== undefined && ws.protocol !== SUBPROTOCOL) {
                fail(new Error(`websocket: the server selected subprotocol ${JSON.stringify(ws.protocol)}, not ${SUBPROTOCOL}`));
                return;
            }
            done = true;
            clearTimeout(t);
            resolve(conn);
        });
        ws.addEventListener('error', (ev) => fail(new Error(`websocket: cannot open: ${ev?.message ?? 'error'}`)));
        ws.addEventListener('close', (ev) => fail(new Error(`websocket: closed before opening (${ev.code} ${ev.reason})`)));
    });
}
//# sourceMappingURL=websocket.js.map