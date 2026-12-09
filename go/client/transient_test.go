package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/web"
)

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

var _ net.Error = timeoutErr{}

func TestIsAuthTellsRefusalsFromTransientErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		auth bool
	}{
		{"signed out", client.ErrSignedOut, true},
		{"the hub's 401", &web.HTTPError{Status: 401}, true},
		{"the hub's 403", &web.HTTPError{Status: 403}, true},
		{"the hub's 503", &web.HTTPError{Status: 503}, false},
		{"a revoked refresh token", &client.TokenError{Code: "invalid_grant"}, true},
		{"a client the provider does not know", &client.TokenError{Code: "invalid_client"}, true},
		{"the provider failing", &client.TokenError{Code: "server_error"}, false},
		{"the provider busy", &client.TokenError{Code: "temporarily_unavailable"}, false},
		{"a 400 from the token endpoint", &client.StatusError{Status: 400}, true},
		{"a 401 from the token endpoint", &client.StatusError{Status: 401}, true},
		{"a 500 from the token endpoint", &client.StatusError{Status: 500}, false},
		{"a 429 from the token endpoint", &client.StatusError{Status: 429}, false},
		{"a timeout", timeoutErr{}, false},
		{"a refused connection", &net.OpError{Op: "dial", Err: errors.New("connection refused")}, false},
		{"the caller giving up", context.DeadlineExceeded, false},
		{"joined with a refusal", errors.Join(errors.New("cannot reach"), &client.TokenError{Code: "invalid_grant"}), true},
	}
	for _, tt := range tests {
		if got := client.IsAuth(tt.err); got != tt.auth {
			t.Errorf("%s: IsAuth = %v, want %v", tt.name, got, tt.auth)
		}
	}
}

// A token source that cannot be reached is not a refused sign-in: Connect answers an error that is not an auth
// error, so its caller retries instead of signing the user out.
func TestConnectTransientTokenErrorIsNotAuth(t *testing.T) {
	base := testHub(t, time.Minute)
	for _, err := range []error{timeoutErr{}, &client.StatusError{Status: 503}, &client.TokenError{Code: "server_error"}} {
		_, got := client.Connect(context.Background(), client.Options{Base: base, Client: web.ClientInfo{Name: "test", Version: "1"},
			Tokens: client.TokenFunc(func(context.Context, bool) (string, error) { return "", err })})
		if got == nil || client.IsAuth(got) {
			t.Errorf("%v: Connect = %v, want a transient error", err, got)
		}
		if !errors.Is(got, err) {
			t.Errorf("%v: Connect = %v lost its cause", err, got)
		}
	}
	_, got := client.Connect(context.Background(), client.Options{Base: base, Client: web.ClientInfo{Name: "test", Version: "1"},
		Tokens: client.TokenFunc(func(context.Context, bool) (string, error) { return "", client.ErrSignedOut })})
	if !client.IsAuth(got) {
		t.Errorf("signed out: Connect = %v, want an auth error", got)
	}
}

// A token source that hangs fails after its timeout instead of wedging Connect.
func TestConnectBoundsTheTokenFetch(t *testing.T) {
	old := *client.TokenTimeout
	*client.TokenTimeout = 50 * time.Millisecond
	defer func() { *client.TokenTimeout = old }()
	base := testHub(t, time.Minute)
	start := time.Now()
	_, err := client.Connect(context.Background(), client.Options{Base: base, Client: web.ClientInfo{Name: "test", Version: "1"},
		Tokens: client.TokenFunc(func(ctx context.Context, _ bool) (string, error) { <-ctx.Done(); return "", ctx.Err() })})
	if err == nil || client.IsAuth(err) || time.Since(start) > 5*time.Second {
		t.Fatalf("Connect = %v after %v, want a transient timeout", err, time.Since(start))
	}
}

// The keeper retries a refresh that failed for a transient reason, and the session outlives the outage.
func TestKeeperRetriesTransientFailures(t *testing.T) {
	oldBase := *client.BackoffBase
	*client.BackoffBase = 20 * time.Millisecond
	defer func() { *client.BackoffBase = oldBase }()
	const life = 3 * time.Second
	base := testHub(t, life)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var up atomic.Bool
	var failed, later atomic.Int32
	var authErrs, retries atomic.Int32
	src := client.TokenFunc(func(context.Context, bool) (string, error) {
		if up.Load() {
			if failed.Add(1) <= 3 {
				return "", timeoutErr{} // the network is down for the first refreshes
			}
			later.Add(1)
		}
		return "user-token", nil
	})
	c, err := client.Connect(ctx, client.Options{Base: base, Tokens: src, Client: web.ClientInfo{Name: "test", Version: "1"},
		OnAuthError:    func(error) { authErrs.Add(1) },
		OnRefreshError: func(error) { retries.Add(1) }})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	up.Store(true)
	select {
	case <-c.Session.Done():
		t.Fatalf("the session ended after a transient outage: %v (failed %d, later %d)", c.Session.Err(), failed.Load(), later.Load())
	case <-time.After(2 * life):
	}
	if failed.Load() < 4 || later.Load() == 0 {
		t.Fatalf("the keeper made %d token requests, %d of them after the outage", failed.Load(), later.Load())
	}
	if authErrs.Load() != 0 {
		t.Fatalf("OnAuthError ran %d times for transient failures", authErrs.Load())
	}
	if retries.Load() != 3 {
		t.Fatalf("OnRefreshError ran %d times, want once per failed refresh", retries.Load())
	}
}

// A status report that arrives while the keeper waits out a backoff does not cut the wait short, even when the
// report says the sign-in is about to end.
func TestKeeperBackoffSurvivesStatusReports(t *testing.T) {
	oldBase := *client.BackoffBase
	*client.BackoffBase = 400 * time.Millisecond
	defer func() { *client.BackoffBase = oldBase }()
	base := testHub(t, time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c, err := client.Connect(ctx, client.Options{Base: base, Tokens: client.StaticToken("user-token"), Client: web.ClientInfo{Name: "test", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	kctx, stop := context.WithCancel(ctx)
	finished := make(chan struct{})
	defer func() { stop(); <-finished }()
	k := client.NewKeeper()
	calls := make(chan time.Time, 8)
	go func() {
		defer close(finished)
		k.Run(kctx, c.Session, func(context.Context, bool) (string, error) {
			calls <- time.Now()
			return "", timeoutErr{}
		}, time.Now())
	}()
	first := <-calls
	time.Sleep(20 * time.Millisecond)
	k.Report(time.Now().Add(time.Second)) // near its end: renews now unless a backoff is pending
	select {
	case second := <-calls:
		if d := second.Sub(first); d < 150*time.Millisecond {
			t.Fatalf("the keeper retried after %v, before its backoff of at least 200ms", d)
		}
	case <-ctx.Done():
		t.Fatal("the keeper never retried")
	}
}

// A sign-in the provider revoked ends the keeper: no retry brings it back.
func TestKeeperStopsOnRevokedSignIn(t *testing.T) {
	const life = 2 * time.Second
	base := testHub(t, life)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var up atomic.Bool
	var calls atomic.Int32
	got := make(chan error, 8)
	src := client.TokenFunc(func(context.Context, bool) (string, error) {
		if up.Load() {
			calls.Add(1)
			return "", errors.Join(client.ErrSignedOut, &client.TokenError{Code: "invalid_grant"})
		}
		return "user-token", nil
	})
	c, err := client.Connect(ctx, client.Options{Base: base, Tokens: src, Client: web.ClientInfo{Name: "test", Version: "1"},
		OnAuthError: func(err error) { got <- err }})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	up.Store(true)
	select {
	case err := <-got:
		if !client.IsAuth(err) {
			t.Fatalf("OnAuthError got %v, want an auth error", err)
		}
	case <-ctx.Done():
		t.Fatal("the keeper never reported the revoked sign-in")
	}
	// The session ends with its sign-in, and the keeper asked only once.
	select {
	case <-c.Session.Done():
	case <-ctx.Done():
		t.Fatal("the session outlived its sign-in")
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("the keeper asked the token source %d times for a revoked sign-in", n)
	}
}

func TestBackoff(t *testing.T) {
	for attempt, max := range []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second, 30 * time.Second} {
		for range 50 {
			d := client.Backoff(attempt)
			if d < max/2 || d > max {
				t.Fatalf("Backoff(%d) = %v, want within [%v, %v]", attempt, d, max/2, max)
			}
		}
	}
	if d := client.Backoff(-1); d > 500*time.Millisecond {
		t.Fatalf("Backoff(-1) = %v", d)
	}
}

// providerHub is an identity provider with a discovery document and a token endpoint that answers as asked.
type providerHub struct {
	srv       *httptest.Server
	mu        sync.Mutex
	discovery int
	token     func(w http.ResponseWriter)
}

func newProvider(t *testing.T) *providerHub {
	t.Helper()
	p := &providerHub{}
	mux := http.NewServeMux()
	p.srv = httptest.NewServer(mux)
	t.Cleanup(p.srv.Close)
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		p.mu.Lock()
		p.discovery++
		n := p.discovery
		p.mu.Unlock()
		if n == 1 {
			http.Error(w, "starting up", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(client.Provider{Issuer: p.srv.URL, AuthorizationEndpoint: p.srv.URL + "/auth", TokenEndpoint: p.srv.URL + "/token"})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, _ *http.Request) {
		p.mu.Lock()
		f := p.token
		p.mu.Unlock()
		f(w)
	})
	return p
}

func (p *providerHub) answer(f func(w http.ResponseWriter)) {
	p.mu.Lock()
	p.token = f
	p.mu.Unlock()
}

func oauthError(code string, status int) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
	}
}

// A provider that fails or is unreachable keeps the sign-in; one that refuses the refresh token ends it.
func TestOIDCSourceTransientAndPermanentRefusals(t *testing.T) {
	p := newProvider(t)
	stored := &client.Tokens{AccessToken: "old", RefreshToken: "refresh", Expiry: time.Now().Add(-time.Minute)}
	newSource := func() *client.OIDCSource {
		return &client.OIDCSource{
			OIDC: &client.OIDC{Issuer: p.srv.URL, ClientID: "webapp"},
			Load: func() (*client.Tokens, error) { c := *stored; return &c, nil },
			Save: func(n *client.Tokens) error { stored = n; return nil },
		}
	}
	ctx := context.Background()
	src := newSource()

	// The discovery document failed once: not kept, so the next call asks again.
	if _, err := src.Token(ctx, true); err == nil || client.IsAuth(err) {
		t.Fatalf("discovery answering 503: %v, want a transient error", err)
	}
	transient := map[string]func(http.ResponseWriter){
		"a 503":                   func(w http.ResponseWriter) { http.Error(w, "down", http.StatusServiceUnavailable) },
		"a 500":                   func(w http.ResponseWriter) { http.Error(w, "oops", http.StatusInternalServerError) },
		"server_error":            oauthError("server_error", http.StatusInternalServerError),
		"temporarily_unavailable": oauthError("temporarily_unavailable", http.StatusServiceUnavailable),
	}
	for name, f := range transient {
		p.answer(f)
		if _, err := src.Token(ctx, true); err == nil || client.IsAuth(err) {
			t.Errorf("%s: %v, want a transient error", name, err)
		}
	}
	permanent := map[string]func(http.ResponseWriter){
		"invalid_grant":  oauthError("invalid_grant", http.StatusBadRequest),
		"a bare 401":     func(w http.ResponseWriter) { http.Error(w, "no", http.StatusUnauthorized) },
		"a bare 400":     func(w http.ResponseWriter) { http.Error(w, "no", http.StatusBadRequest) },
		"invalid_client": oauthError("invalid_client", http.StatusUnauthorized),
	}
	for name, f := range permanent {
		p.answer(f)
		if _, err := src.Token(ctx, true); !errors.Is(err, client.ErrSignedOut) || !client.IsAuth(err) {
			t.Errorf("%s: %v, want signed out", name, err)
		}
	}
	// The same failures, when the old access token still lasts and nothing forces a renewal, hand it out.
	stored = &client.Tokens{AccessToken: "still-good", RefreshToken: "refresh", Expiry: time.Now().Add(time.Minute)}
	p.answer(transient["a 503"])
	if tok, err := src.Token(ctx, false); err != nil || tok != "still-good" {
		t.Errorf("an unreachable provider with a token left: %q, %v", tok, err)
	}
	// And it renews when the provider is back.
	p.answer(func(w http.ResponseWriter) {
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "new", "expires_in": 3600})
	})
	if tok, err := src.Token(ctx, true); err != nil || tok != "new" || stored.RefreshToken != "refresh" {
		t.Errorf("after the provider is back: %q, %v, refresh %q", tok, err, stored.RefreshToken)
	}
}
