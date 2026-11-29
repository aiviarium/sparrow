package pipe

import "syscall"

func getPeerCred(fd uintptr) (*PeerCred, error) {
	u, err := syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	if err != nil {
		return nil, err
	}
	return &PeerCred{UID: u.Uid, GID: u.Gid, PID: u.Pid}, nil
}
