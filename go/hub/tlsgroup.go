package hub

import (
	"crypto/tls"

	"github.com/aiviarium/sparrow/go/transport"
)

// logTLSGroup records the key exchange group a link negotiated
// (sparrow.security.key_exchange): at debug when it is a hybrid
// post-quantum group, and at info when the peer offered only classical ones.
// A classical peer still connects.
func (h *Hub) logTLSGroup(conn transport.Conn, msg string, args ...any) {
	st := transport.TLSState(conn)
	if st == nil || st.CurveID == 0 {
		return // a binding without TLS (memory, pipe, ws://), or TLS 1.2 without ECDHE
	}
	args = append(args, "tls_group", st.CurveID.String())
	if HybridGroup(st.CurveID) {
		h.log.Debug(msg, args...)
		return
	}
	h.log.Info(msg+"; the key exchange was classical, not post-quantum", args...)
}

// HybridGroup reports whether a TLS key exchange group is a hybrid of a
// classical and a post-quantum key exchange.
func HybridGroup(id tls.CurveID) bool {
	switch id {
	case tls.X25519MLKEM768, tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024:
		return true
	}
	return false
}
