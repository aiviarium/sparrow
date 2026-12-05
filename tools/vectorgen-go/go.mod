module github.com/aiviarium/sparrow/tools/vectorgen-go

go 1.27.0

// CI builds with the newest patch release; consumers need only 1.27.0, for
// crypto/mldsa and the post-quantum TLS defaults.
toolchain go1.27.4

require github.com/fxamacker/cbor/v2 v2.9.6

require github.com/x448/float16 v0.8.4 // indirect
