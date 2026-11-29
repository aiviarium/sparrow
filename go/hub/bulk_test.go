package hub

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
)

// TestBulkDownload sends SPARROW_BULK_MB MiB (100 to 500 is the range
// apply bundles and images need) from a dial-in node through the hub to a
// client, over WebTransport and WebSocket, checks every byte with a
// SHA-256, and logs the throughput and the hub's heap. It is skipped unless
// SPARROW_BULK_MB is set:
//
//	SPARROW_BULK_MB=256 go test ./hub -run TestBulkDownload -v
//
// SPARROW_BULK_CHUNK sets the node's write size in KiB (default 256).
func TestBulkDownload(t *testing.T) {
	mb, _ := strconv.Atoi(os.Getenv("SPARROW_BULK_MB"))
	if mb <= 0 {
		t.Skip("set SPARROW_BULK_MB to run the bulk byte-stream test")
	}
	chunkKiB, _ := strconv.Atoi(os.Getenv("SPARROW_BULK_CHUNK"))
	if chunkKiB <= 0 {
		chunkKiB = 256
	}
	size := int64(mb) << 20
	for _, binding := range transports {
		t.Run(binding, func(t *testing.T) {
			f := newFixture(t, nil)
			f.secret("bulk-1", "bulk-cred")
			f.commit(&admin.Config{
				Nodes:      map[string]*admin.NodeConfig{"bulk": dialInConfig("bulk-1")},
				Extensions: policy(grant("user:alice", "bulk", "use")),
			})
			want := bulkNode(t, f, binding, chunkKiB<<10)
			cli := f.client(binding, aliceToken)
			waitFacet(t, cli, "bulk")

			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()
			start := time.Now()
			cc, err := cli.Open(ctx, "bulk", "download", uint64(size), nil)
			if err != nil {
				t.Fatal(err)
			}
			h := sha256.New()
			n, err := io.Copy(h, cc.Reader(0))
			if err != nil {
				t.Fatal(err)
			}
			if err := cc.Wait(ctx); err != nil {
				t.Fatal(err)
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			if n != size {
				t.Fatalf("got %d bytes, want %d", n, size)
			}
			if got := fmt.Sprintf("%x", h.Sum(nil)); got != want(size) {
				t.Fatalf("sha256 %s, want %s", got, want(size))
			}
			st := cli.Session().Stats()
			t.Logf("%s: %d MiB in %v: %.0f MiB/s (%.2f Gbit/s); heap in use %+.1f MiB, total allocated %.0f MiB; client session %+v",
				binding, mb, elapsed.Round(time.Millisecond), float64(size)/(1<<20)/elapsed.Seconds(),
				float64(size)*8/1e9/elapsed.Seconds(),
				float64(int64(after.HeapInuse)-int64(before.HeapInuse))/(1<<20),
				float64(after.TotalAlloc-before.TotalAlloc)/(1<<20), st)
		})
	}
}

// bulkNode dials in as node "bulk" with a download method that writes a
// repeating pattern in writes of chunk bytes. It returns the SHA-256 of
// the first n bytes of the pattern.
func bulkNode(t *testing.T, f *fixture, binding string, chunk int) func(n int64) string {
	t.Helper()
	pattern := make([]byte, chunk)
	for i := range pattern {
		pattern[i] = byte(i * 7)
	}
	b := nd.NewFacet("bulk", "1.0.0")
	b.Service("Bulk").Method("download", nd.Uint, nd.ByteStream(), func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		w := c.Writer(ctx, 0)
		for left := int(in.(uint64)); left > 0; {
			k := min(left, len(pattern))
			if _, err := w.Write(pattern[:k]); err != nil {
				return nil, err
			}
			left -= k
		}
		return nil, w.Close()
	})
	n := nd.New(nd.Options{Auth: linkAuth("bulk-cred"), Logger: testLogger(t)})
	if _, err := n.Add(tctx(t), b.MustBuild()); err != nil {
		t.Fatal(err)
	}
	if err := n.Dial(tctx(t), f.url(binding), nd.DialOptions{CertHashes: [][]byte{f.certHash}}); err != nil {
		t.Fatal(err)
	}
	f.onCleanup(n.Close)
	waitNode(t, f.h, "bulk", true)
	return func(n int64) string {
		h := sha256.New()
		for left := n; left > 0; {
			k := min(left, int64(len(pattern)))
			h.Write(pattern[:k])
			left -= k
		}
		return fmt.Sprintf("%x", h.Sum(nil))
	}
}
