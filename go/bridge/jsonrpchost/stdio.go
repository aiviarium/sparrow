package jsonrpchost

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/textproto"
	"strconv"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
)

// errTooLarge is a message over the limit, which has been skipped.
var errTooLarge = errors.New("message over the limit")

// frames reads and writes the messages of a byte stream
// (sparrow.bridges.jsonrpc.stdio.stdio_framing): one to a line where the
// first byte after white space is `{` or `[`, and otherwise each after a
// `Content-Length` header and a blank line, as the language server protocol
// frames them. Answers go out in the framing that was read.
type frames struct {
	br  *bufio.Reader
	tp  *textproto.Reader
	lsp bool
}

func newFrames(in io.Reader) (*frames, error) {
	br := bufio.NewReaderSize(in, host.MaxBody+1)
	for {
		b, err := br.ReadByte()
		if err != nil {
			return nil, err
		}
		if b != ' ' && b != '\t' && b != '\r' && b != '\n' {
			_ = br.UnreadByte()
			return &frames{br: br, tp: textproto.NewReader(br), lsp: b != '{' && b != '['}, nil
		}
	}
}

// read returns the next message, errTooLarge for one over host.MaxBody.
func (f *frames) read() ([]byte, error) {
	if f.lsp {
		h, err := f.tp.ReadMIMEHeader()
		if err != nil {
			return nil, err
		}
		n, err := strconv.Atoi(h.Get("Content-Length"))
		if err != nil || n < 0 {
			return nil, errors.New("a message needs a Content-Length header")
		}
		if n > host.MaxBody {
			_, err = io.CopyN(io.Discard, f.br, int64(n))
			return nil, skipped(err)
		}
		msg := make([]byte, n)
		_, err = io.ReadFull(f.br, msg)
		return msg, err
	}
	for {
		line, err := f.br.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			for errors.Is(err, bufio.ErrBufferFull) {
				_, err = f.br.ReadSlice('\n')
			}
			return nil, skipped(err)
		}
		if t := bytes.TrimSpace(line); len(t) > 0 {
			return append([]byte(nil), t...), nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// skipped is the result of skipping a message that is over the limit:
// errTooLarge, or the error that kept it from being skipped.
func skipped(err error) error {
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return errTooLarge
}

// frame wraps a message for writing.
func (f *frames) frame(msg []byte) []byte {
	if f.lsp {
		return append(fmt.Appendf(nil, "Content-Length: %d\r\n\r\n", len(msg)), msg...)
	}
	return append(msg[:len(msg):len(msg)], '\n')
}

// Serve speaks JSON-RPC over a byte stream, as `sparrow rpc` does on its
// standard input and output, for the hub-wide endpoint or, with a facet's
// listed name, that facet's (sparrow.bridges.jsonrpc.stdio). Each call may
// take timeout, none where it is 0. It returns when the input ends, after
// the calls it started.
func Serve(ctx context.Context, s *session.Session, facet string, timeout time.Duration, in io.Reader, out io.Writer) error {
	e := &endpoint{s: s, facet: facet, timeout: timeout}
	fr, err := newFrames(in)
	if err != nil {
		return ended(ctx, err)
	}
	var mu sync.Mutex
	write := func(msg []byte) {
		if msg != nil {
			mu.Lock()
			_, _ = out.Write(fr.frame(msg))
			mu.Unlock()
		}
	}
	p := newPool()
	defer p.wg.Wait()
	for {
		msg, err := fr.read()
		switch {
		case errors.Is(err, errTooLarge):
			write(encode(reply(nil, nil, failure(nil, nil, &session.Error{Code: status.MessageTooLarge, Message: "the message is over 1 MiB"}))))
		case err != nil:
			return ended(ctx, err)
		default:
			p.do(func() { write(e.message(ctx, msg)) })
		}
	}
}

// ended is the result of a stream that ends: nothing for its end or its
// context's.
func ended(ctx context.Context, err error) error {
	if errors.Is(err, io.EOF) || ctx.Err() != nil {
		return nil
	}
	return err
}
