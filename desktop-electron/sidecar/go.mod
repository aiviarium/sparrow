module github.com/aiviarium/sparrow/desktop-electron/sidecar

go 1.26.0

replace (
	github.com/aiviarium/sparrow/desktop => ../../desktop
	github.com/aiviarium/sparrow/go => ../../go
)

require (
	github.com/aiviarium/sparrow/desktop v0.0.0
	github.com/aiviarium/sparrow/go v0.0.0
)

require (
	github.com/coder/websocket v1.8.14 // indirect
	github.com/dunglas/httpsfv v1.1.0 // indirect
	github.com/quic-go/qpack v0.6.0 // indirect
	github.com/quic-go/quic-go v0.59.0 // indirect
	github.com/quic-go/webtransport-go v0.10.0 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.42.0 // indirect
)
