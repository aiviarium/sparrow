//go:build !linux

package pipe

func getPeerCred(uintptr) (*PeerCred, error) { return nil, ErrNoPeerCred }
