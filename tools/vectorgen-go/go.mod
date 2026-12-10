module github.com/aiviarium/sparrow/tools/vectorgen-go

go 1.27.0

require (
	github.com/aiviarium/sparrow/go v0.0.0
	github.com/fxamacker/cbor/v2 v2.9.6
)

require github.com/x448/float16 v0.8.4 // indirect

replace github.com/aiviarium/sparrow/go => ../../go
