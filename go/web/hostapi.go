package web

// HostAPIVersion is the host API version this host serves: the version a
// client sends as ClientInfo.HostAPI and a module's hostApi range is checked
// against. It is the one the release manifest (sparrow version --json)
// reports as sparrow.host-api.
const HostAPIVersion = "1.0.0"
