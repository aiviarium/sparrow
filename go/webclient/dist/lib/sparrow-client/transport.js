// Browser transport selection (spec 4.8): tries WebTransport first with a
// short timeout, falls back to WebSocket, and remembers the winner per origin.
import { connectWebSocket, connectWebTransport, } from '@aiviarium/sparrow';
const defaultPreferenceCache = new Map();
function originKey(endpoints) {
    const raw = endpoints.webtransport ?? endpoints.websocket ?? '';
    try {
        return new URL(raw).origin;
    }
    catch {
        return raw;
    }
}
/**
 * Connects over WebTransport first (unless the origin cache prefers WebSocket),
 * falling back to WebSocket on error or timeout (spec 4.8).
 */
export async function connectBrowserTransport(endpoints, opts = {}) {
    const cache = opts.preferenceCache ?? defaultPreferenceCache;
    const key = originKey(endpoints);
    const preferred = cache.get(key);
    const hasWT = Boolean(endpoints.webtransport) &&
        Boolean(opts.WebTransport ?? globalThis.WebTransport);
    const hasWS = Boolean(endpoints.websocket);
    const tryWT = async () => {
        const url = endpoints.webtransport;
        const conn = await connectWebTransport(url, {
            WebTransport: opts.WebTransport,
            serverCertificateHashes: opts.serverCertificateHashes,
            timeoutMs: opts.webTransportTimeoutMs ?? 3000,
            signal: opts.signal,
        });
        cache.set(key, 'webtransport');
        return { conn, binding: 'webtransport', endpoint: url };
    };
    const tryWS = async () => {
        const url = endpoints.websocket;
        const conn = await connectWebSocket(url, {
            WebSocket: opts.WebSocket,
            timeoutMs: opts.webSocketTimeoutMs ?? 10_000,
            signal: opts.signal,
        });
        cache.set(key, 'websocket');
        return { conn, binding: 'websocket', endpoint: url };
    };
    if (preferred === 'websocket' && hasWS) {
        try {
            return await tryWS();
        }
        catch (wsErr) {
            if (hasWT) {
                try {
                    return await tryWT();
                }
                catch {
                    throw wsErr;
                }
            }
            throw wsErr;
        }
    }
    if (hasWT) {
        try {
            return await tryWT();
        }
        catch (wtErr) {
            if (opts.signal?.aborted)
                throw wtErr;
            if (hasWS)
                return await tryWS();
            throw wtErr;
        }
    }
    if (hasWS) {
        return await tryWS();
    }
    throw new Error('transport: no usable WebTransport or WebSocket endpoint available');
}
//# sourceMappingURL=transport.js.map