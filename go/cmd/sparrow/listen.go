package main

import (
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"

	"github.com/aiviarium/sparrow/go/hub"
)

// listener is a TCP listener (WebSocket, the Web Profile, the gateway) and
// a UDP one (WebTransport); either may be nil in the webtransport and
// websocket form.
type listener struct {
	pc     net.PacketConn
	ln     net.Listener
	signIn bool
}

func (l listener) close() {
	if l.pc != nil {
		l.pc.Close()
	}
	if l.ln != nil {
		l.ln.Close()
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
		ln, err := net.Listen("tcp", lc.Addr)
		if err != nil {
			return fail(err)
		}
		// WebTransport takes the same port, also when it is 0, so that a
		// client that reached the hub at host:port can dial both.
		pc, err := net.ListenPacket("udp", ln.Addr().String())
		if err != nil {
			ln.Close()
			return fail(err)
		}
		ls = append(ls, listener{pc: pc, ln: ln, signIn: lc.SignIn})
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

// signInWrapper marks the requests whose sessions and gateway calls must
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
			if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil && slices.Contains(addrs, ap.Addr().Unmap()) {
				marked.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
