// The transport abstraction a session runs on. Every binding of this
// library has only the shared lane (pipe 4.7, WebSocket 4.6, in-memory), so
// a Conn moves whole messages on one ordered, bidirectional stream. Leased
// streams (WebTransport, 4.5) are not implemented.
/** Sending on a closed connection. */
export class ConnClosedError extends Error {
    constructor(message = 'transport: connection closed') {
        super(message);
        this.name = 'ConnClosedError';
    }
}
//# sourceMappingURL=transport.js.map