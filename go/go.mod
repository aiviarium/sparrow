module github.com/aiviarium/sparrow/go

go 1.27.0

// CI builds with the newest patch release; consumers need only 1.27.0, for
// crypto/mldsa and the post-quantum TLS defaults.
toolchain go1.27.4

require (
	github.com/coder/websocket v1.8.14
	github.com/fxamacker/cbor/v2 v2.9.6
	github.com/pires/go-proxyproto v0.16.0
	github.com/quic-go/quic-go v0.59.0
	github.com/quic-go/webtransport-go v0.10.0
)

require (
	github.com/dunglas/httpsfv v1.1.0 // indirect
	github.com/quic-go/qpack v0.6.0 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	golang.org/x/crypto v0.58.0 // indirect
	golang.org/x/net v0.61.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)
