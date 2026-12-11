package main

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/aiviarium/sparrow/go/hub"
	"github.com/pires/go-proxyproto"
)

// listener is a TCP listener (WebSocket, the Web Profile, the hosted protocols) and
// a UDP one (WebTransport); either may be nil in the webtransport and
// websocket form.
type listener struct {
	pc     net.PacketConn
	ln     net.Listener
	signIn bool
	// proxy says ln takes PROXY protocol headers on TCP
	// (sparrow.reference_server.listen_proxy_protocol).
	proxy bool
}

func (l listener) close() {
	if l.pc != nil {
		l.pc.Close()
	}
	if l.ln != nil {
		l.ln.Close()
	}
}

// listenBoth binds one port for both transports (sparrow.reference_server.listen_one_port).
// TCP and UDP have independent port allocators. A TCP port chosen by
// the kernel can already belong to an unrelated UDP socket.
func listenBoth(addr string, packet func(string, string) (net.PacketConn, error)) (net.Listener, net.PacketConn, error) {
	_, port, _ := net.SplitHostPort(addr)
	const attempts = 8
	for attempt := 1; ; attempt++ {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return nil, nil, err
		}
		pc, err := packet("udp", ln.Addr().String())
		if err == nil {
			return ln, pc, nil
		}
		ln.Close()
		if port != "0" || attempt >= attempts || !errors.Is(err, syscall.EADDRINUSE) {
			return nil, nil, err
		}
	}
}

// listen opens the listeners and fills in a's endpoints.
func listen(c *Config, a *Addrs) ([]listener, error) {
	if len(c.Listen) == 0 {
		l, err := listenPair(c, a)
		if err != nil {
			return nil, err
		}
		return []listener{l}, nil
	}
	var ls []listener
	fail := func(err error) ([]listener, error) {
		for _, l := range ls {
			l.close()
		}
		return nil, err
	}
	for _, lc := range c.Listen {
		ln, pc, err := listenBoth(lc.Addr, net.ListenPacket)
		if err != nil {
			return fail(err)
		}
		if lc.ProxyProtocol {
			// Only the TCP listener: WebTransport takes no header
			// (sparrow.reference_server.proxy_protocol_tcp_only). USE takes a
			// header when one is sent and otherwise serves the socket peer,
			// since not every local proxy sends one. Only version 2 is
			// taken.
			ln = &proxyproto.Listener{Listener: ln, ReadHeaderTimeout: 10 * time.Second,
				ConnPolicy: func(proxyproto.ConnPolicyOptions) (proxyproto.Policy, error) {
					return proxyproto.USE, nil
				},
				ValidateHeader: func(h *proxyproto.Header) error {
					if h.Version != 2 {
						return errors.New("the hub takes PROXY protocol version 2 only")
					}
					return nil
				}}
		}
		ls = append(ls, listener{pc: pc, ln: ln, signIn: lc.SignIn, proxy: lc.ProxyProtocol})
		hp := hostPort(ln.Addr(), c.Hosts)
		if lc.Host != "" {
			_, port, _ := net.SplitHostPort(hp)
			hp = net.JoinHostPort(lc.Host, port)
		}
		la := ListenerAddrs{WebTransport: "https://" + hp + "/sparrow/wt", WebSocket: "wss://" + hp + "/sparrow/ws"}
		if c.Web.Enabled {
			la.Web = "https://" + hp
		}
		a.Listeners = append(a.Listeners, la)
	}
	adv := a.Listeners[0]
	for i, lc := range c.Listen {
		if h, _, _ := net.SplitHostPort(lc.Addr); !isLoopback(h) {
			adv = a.Listeners[i]
			break
		}
	}
	if pub := strings.TrimRight(c.PublicURL, "/"); pub != "" {
		host := strings.TrimPrefix(strings.TrimPrefix(pub, "https://"), "http://")
		adv = ListenerAddrs{WebTransport: "https://" + host + "/sparrow/wt", WebSocket: "ws" + strings.TrimPrefix(pub, "http") + "/sparrow/ws"}
		if c.Web.Enabled {
			adv.Web = pub
		}
	}
	a.WebTransport, a.WebSocket, a.Web = adv.WebTransport, adv.WebSocket, adv.Web
	return ls, nil
}

// listenPair opens the webtransport and websocket form's listeners.
func listenPair(c *Config, a *Addrs) (listener, error) {
	var l listener
	var err error
	if c.WebTransport != "" {
		if l.pc, err = net.ListenPacket("udp", c.WebTransport); err != nil {
			return l, err
		}
		a.WebTransport = "https://" + hostPort(l.pc.LocalAddr(), c.Hosts) + "/sparrow/wt"
	}
	if c.WebSocket != "" {
		if l.ln, err = net.Listen("tcp", c.WebSocket); err != nil {
			l.close()
			return l, err
		}
		scheme, httpScheme := "wss://", "https://"
		if c.WebSocketPlain {
			scheme, httpScheme = "ws://", "http://"
		}
		a.WebSocket = scheme + hostPort(l.ln.Addr(), c.Hosts) + "/sparrow/ws"
		if c.Web.Enabled {
			a.Web = httpScheme + hostPort(l.ln.Addr(), c.Hosts)
		}
		if pub := strings.TrimRight(c.PublicURL, "/"); pub != "" {
			a.WebSocket = "ws" + strings.TrimPrefix(pub, "http") + "/sparrow/ws"
			if c.Web.Enabled {
				a.Web = pub
			}
		}
	}
	return l, nil
}

func isLoopback(h string) bool {
	if h == "localhost" {
		return true
	}
	ip, err := netip.ParseAddr(h)
	return err == nil && ip.IsLoopback()
}

// peerKey marks a connection's context with its socket peer, before any
// PROXY protocol header is taken into account.
type peerKey struct{}

// peerAddr returns r's socket peer: the address signInFrom matches, not one
// a PROXY protocol header named (sparrow.reference_server.sign_in_from_peer).
func peerAddr(r *http.Request) string {
	if p, ok := r.Context().Value(peerKey{}).(string); ok {
		return p
	}
	return r.RemoteAddr
}

// peerContext stores c's socket peer in ctx. A PROXY protocol wrapper, and
// TLS over it, report the header's source through RemoteAddr; the raw
// connection under both is the peer.
func peerContext(ctx context.Context, c net.Conn) context.Context {
	if tc, ok := c.(*tls.Conn); ok {
		c = tc.NetConn()
	}
	if pc, ok := c.(*proxyproto.Conn); ok {
		c = pc.Raw()
	}
	return context.WithValue(ctx, peerKey{}, c.RemoteAddr().String())
}

// proxiedSource marks the requests whose address a PROXY protocol header
// named, so that X-Forwarded-For does not replace it. A
// header naming the same address as the socket peer is indistinguishable
// from none, and keeps X-Forwarded-For.
func proxiedSource(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RemoteAddr != peerAddr(r) {
			r = r.WithContext(hub.WithProxySource(r.Context()))
		}
		next.ServeHTTP(w, r)
	})
}

// signInWrapper marks the requests whose sessions and hosted calls must
// sign in (hub.SignInOnly): all of a sign-in listener's, and those from
// one of from on any other.
func signInWrapper(all bool, from []string) func(http.Handler) http.Handler {
	if all {
		return hub.SignInOnly
	}
	if len(from) == 0 {
		return func(h http.Handler) http.Handler { return h }
	}
	var addrs []netip.Addr
	for _, f := range from {
		if a, err := netip.ParseAddr(f); err == nil {
			addrs = append(addrs, a.Unmap())
		}
	}
	return func(next http.Handler) http.Handler {
		marked := hub.SignInOnly(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ap, err := netip.ParseAddrPort(peerAddr(r)); err == nil && slices.Contains(addrs, ap.Addr().Unmap()) {
				marked.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
