//go:build wasip1

package main

import (
	"io"
	"syscall"
)

// stdin reads descriptor 0 with blocking calls. The Go runtime switches stdio
// to non-blocking at start-up and then waits for input through the WASI
// poller, which the editor's WASI host does not offer for a pipe, so the first
// read that finds nothing fails with "not pollable". A blocking read parks
// the whole module until a message comes, which is what the single-threaded
// session expects.
func stdin() io.Reader {
	syscall.SetNonblock(syscall.Stdin, false)
	return fdReader{}
}

type fdReader struct{}

func (fdReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	n, err := syscall.Read(syscall.Stdin, p)
	switch {
	case err != nil:
		return 0, err
	case n == 0:
		return 0, io.EOF
	}
	return n, nil
}
