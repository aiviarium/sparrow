package host_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/internal/bridgetest"
	"github.com/aiviarium/sparrow/go/internal/parcels"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/session"
)

// sessionOf is the pooled session of a token and the call that releases it.
func sessionOf(t *testing.T, h *host.Host, token string) (*session.Session, func()) {
	t.Helper()
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	s, release, err := h.Session(context.Background(), httptest.NewRecorder(), r)
	if err != nil {
		t.Fatal(err)
	}
	return s, release
}

func closed(s *session.Session) bool {
	select {
	case <-s.Done():
		return true
	default:
		return false
	}
}

// A session with a call open is never idle, however quiet the call is, and
// one with none closes two minutes after its last call ended
// (sparrow.bridges.http.calls.session_reuse).
func TestSessionIdle(t *testing.T) {
	e := bridgetest.New(t, []admin.Protocol{admin.HTTP}, false, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", e.URL+"/sparrow/call/"+parcels.Name+"/watchParcel",
		strings.NewReader(`{"id": "`+parcels.SlowID+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer alice")
	resp, err := e.Client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if line, err := bufio.NewReader(resp.Body).ReadString('\n'); err != nil || !strings.Contains(line, "picked up") {
		t.Fatalf("the first event: %q, %v", line, err)
	}

	s, release := sessionOf(t, e.Host, "alice")
	release()
	for i := 1; i <= 5; i++ {
		e.Host.Sweep(time.Now().Add(time.Duration(i) * host.Idle))
		if sessions, _ := e.Host.Open(); sessions != 1 {
			t.Fatalf("the session was swept under an open stream, at sweep %d", i)
		}
	}
	testutil.Never(t, 50*time.Millisecond, func() bool { return closed(s) }, "the session closes under an open stream")

	cancel()
	testutil.Eventually(t, 10*time.Second, func() bool { _, calls := e.Host.Open(); return calls == 0 }, "the stream's call ends")
	e.Host.Sweep(time.Now().Add(host.Idle - time.Second))
	if sessions, _ := e.Host.Open(); sessions != 1 {
		t.Fatal("the session was swept before two minutes without a call")
	}
	e.Host.Sweep(time.Now().Add(host.Idle + time.Second))
	if sessions, _ := e.Host.Open(); sessions != 0 {
		t.Fatalf("%d sessions pooled after two minutes without a call", sessions)
	}
	testutil.Eventually(t, 10*time.Second, func() bool { return closed(s) }, "the idle session closes")
}

// Calls that start together share the caller's session, and none of them
// loses it to another.
func TestSessionShared(t *testing.T) {
	e := bridgetest.New(t, []admin.Protocol{admin.HTTP}, false, nil)
	const n = 8
	got := make([]*session.Session, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			s, release := sessionOf(t, e.Host, "alice-1")
			got[i] = s
			_ = release // held, as an open call holds it
		}()
	}
	close(start)
	wg.Wait()
	for i, s := range got {
		if s != got[0] || closed(s) {
			t.Fatalf("call %d has a session of its own or a closed one", i)
		}
	}
	if sessions, calls := e.Host.Open(); sessions != 2 || calls != n {
		t.Fatalf("%d sessions, %d calls", sessions, calls)
	}
}
