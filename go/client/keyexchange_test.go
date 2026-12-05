package client_test

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport"
	"github.com/aiviarium/sparrow/go/transport/webtransport"
	"github.com/aiviarium/sparrow/go/web"
)

// DialEndpoints negotiates hybrid post-quantum key exchange with a hub's
// WebTransport endpoint pinned by its certificate hash
// (sparrow.security.key_exchange).
func TestDialEndpointsKeyExchangeIsHybrid(t *testing.T) {
	cert, _, err := webtransport.SelfSigned("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	srv := webtransport.NewServer(webtransport.ServerOptions{TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}}, CheckOrigin: func(*http.Request) bool { return true }})
	accepted := make(chan *tls.ConnectionState, 1)
	mux := http.NewServeMux()
	mux.Handle("/sparrow/wt", srv.Handler(func(c *webtransport.Conn, _ *http.Request) {
		accepted <- c.TLSState()
		<-c.Done()
	}))
	srv.WT.H3.Handler = mux
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(pc) }()
	t.Cleanup(func() { _ = srv.Close() })
	sum := sha256.Sum256(cert.Certificate[0])
	resp := &web.ConnectResponse{
		Endpoints:               web.Endpoints{WebTransport: fmt.Sprintf("https://127.0.0.1:%d/sparrow/wt", pc.LocalAddr().(*net.UDPAddr).Port)},
		ServerCertificateHashes: []string{web.EncodeHash(sum[:])},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, _, err := client.DialEndpoints(ctx, resp, nil, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close(status.OK, "")
	// The server sees the session once the client opens its shared lane.
	if _, err := c.SharedLane(ctx); err != nil {
		t.Fatal(err)
	}
	if st := transport.TLSState(c); st == nil || st.CurveID != tls.X25519MLKEM768 {
		t.Fatalf("the client negotiated %v, want X25519MLKEM768", st)
	}
	select {
	case st := <-accepted:
		if st.CurveID != tls.X25519MLKEM768 {
			t.Fatalf("the server negotiated %v, want X25519MLKEM768", st.CurveID)
		}
	case <-ctx.Done():
		t.Fatal("the server saw no session")
	}
}
