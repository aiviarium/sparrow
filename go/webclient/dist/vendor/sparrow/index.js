// @aiviarium/sparrow: Sparrow for TypeScript.
//
// The main entry point is browser-safe (no Node built-ins). The pipe
// binding, which needs node:child_process, is in "@aiviarium/sparrow/pipe";
// the WebSocket and in-memory bindings are also exported here.
export * as cbor from './cbor.js';
export { Float, Raw, Tag, CborError } from './cbor.js';
export * as wire from './wire.js';
export * from './status.js';
export * as schema from './schema.js';
export { FacetBuilder, ServiceBuilder, SchemaError, SchemaState, T, field, optionalField, variant, list, mapOf, optional, stream, byteStream, makeSchema, } from './schema.js';
export { Codec, ValueError, uuidFromString, uuidToString } from './value.js';
export { sha256, sha256Async } from './sha256.js';
export { Session, SparrowError, Router, ClientCall, PROTOCOL_VERSION, SessionDefaults, statusOf, realClock, } from './session.js';
export { ConnClosedError } from './transport.js';
export { memLeasedPair, memPair } from './transport/mem.js';
export { SUBPROTOCOL, connectWebSocket, webSocketConn } from './transport/websocket.js';
export { connectWebTransport, webTransportConn, } from './transport/webtransport.js';
export { MetaKeys } from './wire.js';
//# sourceMappingURL=index.js.map