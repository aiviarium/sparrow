package oracle

import (
	"os"
	"testing"

	"github.com/creachadair/jrpc2"
	"github.com/creachadair/jrpc2/channel"
)

// serverEnv makes the test binary the program of a bridge command: a JSON-RPC
// server on its standard input and output.
const serverEnv = "SPARROW_ORACLE_JSONRPC_SERVER"

func TestMain(m *testing.M) {
	if os.Getenv(serverEnv) != "" {
		jrpc2.NewServer(parcelsRPC(), nil).Start(channel.Header("")(os.Stdin, os.Stdout)).Wait()
		return
	}
	os.Exit(m.Run())
}
