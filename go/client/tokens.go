package client

import (
	"context"
	"errors"
	"sync"
	"time"
)

// RenewMargin is how long before an access token expires a source renews
// it. It is longer than the hub's warning before a session's sign-in ends
// (60 s), so the ticket asked for after that warning names a later end.
const RenewMargin = 3 * time.Minute

// ErrSignedOut means a source has no token and cannot get one without a new
// sign-in.
var ErrSignedOut = errors.New("signed out")

// TokenSource hands out the bearer token sent to a hub's Web Profile
// endpoints. force asks for a new token even if the current one looks
// valid, after the hub refused it.
type TokenSource interface {
	Token(ctx context.Context, force bool) (string, error)
}

// StaticToken is a token that never changes, or no token at all ("").
type StaticToken string

// Token implements TokenSource.
func (t StaticToken) Token(context.Context, bool) (string, error) { return string(t), nil }

// TokenFunc adapts a function to TokenSource.
type TokenFunc func(ctx context.Context, force bool) (string, error)

// Token implements TokenSource.
func (f TokenFunc) Token(ctx context.Context, force bool) (string, error) { return f(ctx, force) }

// ValidFor reports whether the access token has at least d left.
func (t *Tokens) ValidFor(d time.Duration) bool {
	return t != nil && t.AccessToken != "" && time.Until(t.Expiry) > d
}

// OIDCSource keeps an OIDC sign-in fresh: it returns the access token while
// it has more than Margin left, and otherwise trades the refresh token for
// new tokens and saves them. Load and Save let the caller keep the tokens
// where it likes; Cache is used when they are nil.
type OIDCSource struct {
	OIDC   *OIDC
	Cache  *Cache
	Load   func() (*Tokens, error)
	Save   func(*Tokens) error
	Margin time.Duration

	mu sync.Mutex
}

func (s *OIDCSource) margin() time.Duration {
	if s.Margin > 0 {
		return s.Margin
	}
	return RenewMargin
}

func (s *OIDCSource) load() (*Tokens, error) {
	if s.Load != nil {
		return s.Load()
	}
	if s.Cache == nil {
		return nil, nil
	}
	return s.Cache.Get(s.OIDC.Issuer, s.OIDC.ClientID), nil
}

func (s *OIDCSource) save(t *Tokens) error {
	if s.Save != nil {
		return s.Save(t)
	}
	if s.Cache == nil {
		return nil
	}
	return s.Cache.Put(s.OIDC.Issuer, s.OIDC.ClientID, t)
}

// Tokens returns the current tokens, renewed as Token would.
func (s *OIDCSource) Tokens(ctx context.Context, force bool) (*Tokens, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.load()
	if err != nil {
		return nil, err
	}
	if t == nil || t.AccessToken == "" {
		return nil, ErrSignedOut
	}
	if !force && t.ValidFor(s.margin()) {
		return t, nil
	}
	if t.RefreshToken == "" {
		if !force && t.ValidFor(0) {
			return t, nil // cannot renew; use it while it lasts
		}
		return nil, ErrSignedOut
	}
	n, err := s.OIDC.Refresh(ctx, t)
	if err != nil {
		if refusedForGood(err) {
			return nil, errors.Join(ErrSignedOut, err)
		}
		if !force && t.ValidFor(0) {
			return t, nil // the provider is unreachable; the old token still works
		}
		return nil, err
	}
	if err := s.save(n); err != nil {
		return nil, err
	}
	return n, nil
}

// Token implements TokenSource.
func (s *OIDCSource) Token(ctx context.Context, force bool) (string, error) {
	t, err := s.Tokens(ctx, force)
	if err != nil {
		return "", err
	}
	return t.AccessToken, nil
}

// refusedForGood reports whether the provider answered a token request with a refusal that no retry changes
// (invalid_grant, a revoked or expired refresh token, or a 400 or 401). Anything else, such as a network error, a
// timeout or a 5xx, may pass.
func refusedForGood(err error) bool {
	var te *TokenError
	if errors.As(err, &te) {
		return te.Permanent()
	}
	var se *StatusError
	return errors.As(err, &se) && se.Permanent()
}
