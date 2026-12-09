package hub

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/keyauth"
	"github.com/aiviarium/sparrow/go/names"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// EnrollFacetName is the hub's enrollment facet: a program that signed in
// with a key asks to become a node, and an administrator adopts it, or an
// enrollment token adopts it at once. A slice's controller mints tokens for
// its own scope, and a node enrolled with one is added to the slice.
const (
	EnrollFacetName = "sparrow.hub.enroll"
	EnrollVersion   = "1.1.0"
)

// EnrollSecretPrefix starts the name of every hub secret enrollment
// stores: the link credential of an adopted node.
const EnrollSecretPrefix = "enr-"

// Enrollment states sent by Enroll.request.
const (
	EnrollPending  = "pending"
	EnrollApproved = "approved"
	EnrollRejected = "rejected"
)

// EnrollOptions turn on sparrow.hub.enroll.
type EnrollOptions struct {
	// Adopt adds an adopted node with its link credential, already stored
	// as the hub secret secretName. Nil commits it to the hub's own
	// document; a controller that owns the document (such as a fleet manager) adds
	// it there instead.
	Adopt func(ctx context.Context, nodeID, secretName string) error
	// MaxPending caps waiting requests (default 256); PendingTTL drops
	// requests nobody decided on (default 7 days).
	MaxPending int
	PendingTTL time.Duration
	// OnRequest is called when a request starts waiting, for a
	// notification.
	OnRequest func(p EnrollRequest)
}

// EnrollRequest is a waiting request.
type EnrollRequest struct {
	Fingerprint string    `json:"fingerprint"`
	NodeID      string    `json:"nodeId"`
	Facets      []string  `json:"facets,omitempty"`
	Description string    `json:"description,omitempty"`
	Since       time.Time `json:"since"`
}

type enrollToken struct {
	Prefix  string    `json:"prefix"`
	Facets  []string  `json:"facets,omitempty"`
	Uses    int       `json:"uses"`
	Expires time.Time `json:"expires"`
	// Slice is the slice a node enrolled with the token is added to, ""
	// for the hub's own document.
	Slice string `json:"slice,omitempty"`
}

type enrollState struct {
	Pending  map[string]*EnrollRequest `json:"pending"`
	Adopted  map[string]string         `json:"adopted"`  // fingerprint -> node ID
	Rejected map[string]string         `json:"rejected"` // fingerprint -> reason
	Tokens   map[string]*enrollToken   `json:"tokens"`   // SHA-256 of the token -> rule
	// InSlice names the slice whose secrets hold an adopted node's
	// credential: fingerprint -> slice ID, for nodes a slice token added.
	InSlice map[string]string `json:"inSlice,omitempty"`
}

type enroller struct {
	h   *Hub
	def *schema.Facet
	o   EnrollOptions
	mu  sync.Mutex
	st  enrollState
	sub map[string][]chan struct{} // fingerprint -> waiters
}

const enrollFile = "enroll.json"

type actorsKey struct{}

func callActors(ctx context.Context) []Actor {
	a, _ := ctx.Value(actorsKey{}).([]Actor)
	return a
}

func newEnroller(h *Hub, o EnrollOptions) (*enroller, error) {
	if o.MaxPending <= 0 {
		o.MaxPending = 256
	}
	if o.PendingTTL <= 0 {
		o.PendingTTL = 7 * 24 * time.Hour
	}
	e := &enroller{h: h, o: o, sub: map[string][]chan struct{}{}}
	b, err := h.o.Store.Read(enrollFile)
	switch {
	case err == nil:
		if err := json.Unmarshal(b, &e.st); err != nil {
			return nil, fmt.Errorf("hub: %s: %w", enrollFile, err)
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	}
	if e.st.Pending == nil {
		e.st.Pending = map[string]*EnrollRequest{}
	}
	if e.st.Adopted == nil {
		e.st.Adopted = map[string]string{}
	}
	if e.st.Rejected == nil {
		e.st.Rejected = map[string]string{}
	}
	if e.st.Tokens == nil {
		e.st.Tokens = map[string]*enrollToken{}
	}
	if e.st.InSlice == nil {
		e.st.InSlice = map[string]string{}
	}
	return e, nil
}

func (e *enroller) saveLocked() error {
	b, err := json.MarshalIndent(&e.st, "", "  ")
	if err != nil {
		return err
	}
	return e.h.o.Store.Write(enrollFile, b)
}

func (e *enroller) notifyLocked(fp string) {
	for _, c := range e.sub[fp] {
		close(c)
	}
	delete(e.sub, fp)
}

func (e *enroller) expireLocked(now time.Time) {
	for fp, p := range e.st.Pending {
		if now.Sub(p.Since) > e.o.PendingTTL {
			delete(e.st.Pending, fp)
		}
	}
	for k, t := range e.st.Tokens {
		if t.Uses <= 0 || !now.Before(t.Expires) {
			delete(e.st.Tokens, k)
		}
	}
}

func secretFor(fp string) string { return EnrollSecretPrefix + fp[:32] }

func tokenHash(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

func subset(want, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, w := range want {
		ok := false
		for _, a := range allowed {
			if a == w || (strings.HasSuffix(a, ".*") && strings.HasPrefix(w, strings.TrimSuffix(a, "*"))) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// adopt stores a credential for fp and adds the node.
func (e *enroller) adopt(ctx context.Context, fp, nodeID string) error {
	if !names.IsNodeID(nodeID) {
		return &session.Error{Code: status.InvalidArgument, Message: fmt.Sprintf("%q is not a valid node ID", nodeID)}
	}
	if e.o.Adopt == nil {
		// A node of a slice's scope belongs in the slice's document, not in
		// the hub's (hub-admin slices).
		if id, in := e.h.inSliceScope(nodeID); in {
			return &session.Error{Code: status.FailedPrecondition, Message: fmt.Sprintf("node %q lies in the scope of slice %q; its controller adds it (set EnrollOptions.Adopt to hand adopted nodes to a controller, or have the controller mint a slice token)", nodeID, id)}
		}
	}
	sec := secretFor(fp)
	if _, ok := e.h.adm.SecretValue(sec); !ok {
		cred := make([]byte, 32)
		if _, err := rand.Read(cred); err != nil {
			return err
		}
		if err := e.h.adm.SetSecret(sec, []byte(hex.EncodeToString(cred))); err != nil && session.Code(err) != status.AlreadyExists {
			return err
		}
	}
	add := e.o.Adopt
	if add == nil {
		add = e.h.adoptInDocument
	}
	if err := add(ctx, nodeID, sec); err != nil {
		return err
	}
	return e.adopted(fp, nodeID, "")
}

// adopted records that fp is node nodeID, with its credential in the
// slice's secrets when slice is set, and wakes its waiting requests.
func (e *enroller) adopted(fp, nodeID, slice string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.st.Pending, fp)
	delete(e.st.Rejected, fp)
	e.st.Adopted[fp] = nodeID
	if slice != "" {
		e.st.InSlice[fp] = slice
	} else {
		delete(e.st.InSlice, fp)
	}
	e.notifyLocked(fp)
	return e.saveLocked()
}

// credential returns the link credential of the node fp was adopted as.
func (e *enroller) credential(fp string) ([]byte, bool) {
	e.mu.Lock()
	slice := e.st.InSlice[fp]
	e.mu.Unlock()
	if slice == "" {
		return e.h.adm.SecretValue(secretFor(fp))
	}
	e.h.mu.Lock()
	s := e.h.sliceByIDLocked(slice)
	e.h.mu.Unlock()
	if s == nil {
		return nil, false
	}
	return s.mgr.SecretValue(secretFor(fp))
}

// adoptInSlice adds the node fp asked to be to a slice's document as a
// dial-in node, with a new credential stored as a secret of the slice: a
// new revision, confirmed at once, made after any pending commit of the
// slice has ended. The slice's controller sees it on its watch.
func (e *enroller) adoptInSlice(ctx context.Context, fp, nodeID, sliceID string) error {
	if !names.IsNodeID(nodeID) {
		return &session.Error{Code: status.InvalidArgument, Message: fmt.Sprintf("%q is not a valid node ID", nodeID)}
	}
	sec := secretFor(fp)
	for {
		e.h.mu.Lock()
		s := e.h.slices[sliceID]
		e.h.mu.Unlock()
		if s == nil {
			return &session.Error{Code: status.FailedPrecondition, Message: fmt.Sprintf("the hub has no slice %q", sliceID)}
		}
		if id, in := e.h.inSliceScope(nodeID); !in || id != sliceID {
			return &session.Error{Code: status.FailedPrecondition, Message: fmt.Sprintf("node %q is not in the scope of slice %q", nodeID, sliceID)}
		}
		if _, ok := s.mgr.SecretValue(sec); !ok {
			cred := make([]byte, 32)
			if _, err := rand.Read(cred); err != nil {
				return err
			}
			if err := s.mgr.SetSecret(sec, []byte(hex.EncodeToString(cred))); err != nil && session.Code(err) != status.AlreadyExists {
				return err
			}
		}
		snap := s.mgr.Get()
		if snap.State == admin.Pending {
			// Wait for the controller's pending commit to be confirmed or
			// rolled back.
			if err := e.wait(ctx); err != nil {
				return err
			}
			continue
		}
		doc := snap.Config
		if n := doc.Nodes[nodeID]; n != nil {
			if n.CredentialName() == sec {
				return e.adopted(fp, nodeID, sliceID)
			}
			return &session.Error{Code: status.AlreadyExists, Message: fmt.Sprintf("node %q is already configured", nodeID)}
		}
		if doc.Nodes == nil {
			doc.Nodes = map[string]*admin.NodeConfig{}
		}
		doc.Nodes[nodeID] = &admin.NodeConfig{Link: admin.DialIn(sec)}
		_, err := s.mgr.Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc})
		if err == nil {
			return e.adopted(fp, nodeID, sliceID)
		}
		if session.Code(err) != status.Aborted {
			return err
		}
		if err := e.wait(ctx); err != nil {
			return err
		}
	}
}

// wait pauses before an enrollment retries a commit.
func (e *enroller) wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}

// adoptInDocument adds a dial-in node to the hub's own document.
func (h *Hub) adoptInDocument(ctx context.Context, nodeID, secretName string) error {
	for attempt := 0; attempt < 5; attempt++ {
		snap := h.adm.Get()
		doc := snap.Config.Clone()
		if doc.Nodes == nil {
			doc.Nodes = map[string]*admin.NodeConfig{}
		}
		if n := doc.Nodes[nodeID]; n != nil {
			if n.CredentialName() == secretName {
				return nil
			}
			return &session.Error{Code: status.AlreadyExists, Message: fmt.Sprintf("node %q is already configured", nodeID)}
		}
		doc.Nodes[nodeID] = &admin.NodeConfig{Link: admin.DialIn(secretName)}
		_, err := h.adm.Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc})
		if err == nil {
			return nil
		}
		if session.Code(err) != status.Aborted {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return &session.Error{Code: status.Aborted, Message: "the hub's document kept changing; try again"}
}

func strList(v any) []string {
	l, _ := v.([]any)
	out := make([]string, 0, len(l))
	for _, x := range l {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func anyList(s []string) []any {
	out := make([]any, len(s))
	for i, x := range s {
		out[i] = x
	}
	return out
}

func badInput(msg string) error { return &session.Error{Code: status.InvalidArgument, Message: msg} }

func (e *enroller) handler() session.Handler {
	f := e.facet()
	e.def = &f.Def
	return f.Handler()
}

// facet builds sparrow.hub.enroll v1 with its handlers.
func (e *enroller) facet() *nd.Facet {
	b := nd.NewFacet(EnrollFacetName, EnrollVersion)
	reqT := b.Struct("EnrollRequest", nd.Field("nodeId", nd.String), nd.OptionalField("facets", nd.List(nd.String)),
		nd.OptionalField("token", nd.String), nd.OptionalField("description", nd.String))
	updT := b.Struct("EnrollUpdate", nd.Field("state", nd.String), nd.Field("nodeId", nd.String),
		nd.OptionalField("credential", nd.String), nd.OptionalField("reason", nd.String))
	pendT := b.Struct("Pending", nd.Field("fingerprint", nd.String), nd.Field("nodeId", nd.String),
		nd.OptionalField("facets", nd.List(nd.String)), nd.OptionalField("description", nd.String), nd.Field("since", nd.Uint))
	adoptT := b.Struct("AdoptRequest", nd.Field("fingerprint", nd.String), nd.OptionalField("nodeId", nd.String))
	rejectT := b.Struct("RejectRequest", nd.Field("fingerprint", nd.String), nd.OptionalField("reason", nd.String))
	tokReqT := b.Struct("TokenRequest", nd.Field("nodePrefix", nd.String), nd.OptionalField("facets", nd.List(nd.String)),
		nd.OptionalField("uses", nd.Uint), nd.OptionalField("ttlSeconds", nd.Uint), nd.OptionalField("slice", nd.String))
	tokT := b.Struct("Token", nd.Field("token", nd.String), nd.Field("expiresAt", nd.Uint))
	manage := nd.Annotate("sparrow.level", []byte("\x66manage"))
	svc := b.Service("Enroll")
	svc.Method("request", reqT, nd.Stream(updT), e.request)
	svc.Method("list", nd.Unit, nd.List(pendT), func(ctx context.Context, c *session.ServerCall) (any, error) {
		e.mu.Lock()
		defer e.mu.Unlock()
		e.expireLocked(e.h.clock.Now())
		var out []any
		for _, p := range e.st.Pending {
			s := value.Struct{0: p.Fingerprint, 1: p.NodeID, 4: uint64(p.Since.Unix())}
			if len(p.Facets) > 0 {
				s[2] = anyList(p.Facets)
			}
			if p.Description != "" {
				s[3] = p.Description
			}
			out = append(out, s)
		}
		sort.Slice(out, func(i, j int) bool { return out[i].(value.Struct)[4].(uint64) < out[j].(value.Struct)[4].(uint64) })
		if out == nil {
			out = []any{}
		}
		return out, nil
	}, manage)
	svc.Method("adopt", adoptT, nd.Unit, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		s, _ := in.(value.Struct)
		fp, _ := s[0].(string)
		id, _ := s[1].(string)
		e.mu.Lock()
		p := e.st.Pending[fp]
		e.mu.Unlock()
		if p == nil {
			return nil, &session.Error{Code: status.NotFound, Message: "no waiting request with that fingerprint"}
		}
		if id == "" {
			id = p.NodeID
		}
		return nil, e.adopt(ctx, fp, id)
	}, manage)
	svc.Method("reject", rejectT, nd.Unit, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		s, _ := in.(value.Struct)
		fp, _ := s[0].(string)
		reason, _ := s[1].(string)
		if reason == "" {
			reason = "an administrator rejected the request"
		}
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.st.Pending[fp] == nil {
			return nil, &session.Error{Code: status.NotFound, Message: "no waiting request with that fingerprint"}
		}
		delete(e.st.Pending, fp)
		e.st.Rejected[fp] = reason
		e.notifyLocked(fp)
		return nil, e.saveLocked()
	}, manage)
	svc.Method("mintToken", tokReqT, tokT, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		s, _ := in.(value.Struct)
		prefix, _ := s[0].(string)
		uses, _ := s[2].(uint64)
		ttl, _ := s[3].(uint64)
		slice, _ := s[4].(string)
		if uses == 0 {
			uses = 1
		}
		if ttl == 0 {
			ttl = 24 * 3600
		}
		if err := e.mayMint(callActors(ctx), prefix, slice); err != nil {
			return nil, err
		}
		tok, exp, err := e.mint(prefix, strList(s[1]), int(uses), time.Duration(ttl)*time.Second, slice)
		if err != nil {
			return nil, err
		}
		return value.Struct{0: tok, 1: uint64(exp.Unix())}, nil
	}, manage)
	return b.MustBuild()
}

// mayMint checks who may mint a token: manage on sparrow.hub.enroll for
// the hub's document, or manage on the slice's facet for a slice, with a
// node ID prefix inside the slice's scope.
func (e *enroller) mayMint(actors []Actor, prefix, slice string) error {
	h := e.h
	h.mu.Lock()
	pol := h.decide
	s := h.slices[slice]
	h.mu.Unlock()
	if slice == "" {
		for _, a := range actors {
			if pol.Level(a, FacetRef{Name: EnrollFacetName}) < admin.LevelManage {
				return &session.Error{Code: status.PermissionDenied, Message: fmt.Sprintf("%s may mint tokens only for a slice it controls (set slice)", a.Principal)}
			}
		}
		return nil
	}
	if s == nil {
		return &session.Error{Code: status.NotFound, Message: fmt.Sprintf("the hub has no slice %q", slice)}
	}
	for _, a := range actors {
		if pol.Level(a, FacetRef{Name: adminiface.SliceFacetPrefix + slice}) < admin.LevelManage {
			return &session.Error{Code: status.PermissionDenied, Message: fmt.Sprintf("%s does not control slice %q", a.Principal, slice)}
		}
	}
	_, doc, _ := h.adm.Applied()
	if sl := doc.Slices[slice]; sl == nil || !prefixInScope(sl.Scope, prefix) {
		return badInput(fmt.Sprintf("the node ID prefix %q is not inside the scope of slice %q", prefix, slice))
	}
	return nil
}

// prefixInScope reports whether every node ID that starts with prefix lies
// in the scope: the prefix starts with N. for a pattern N.*.
func prefixInScope(scope []string, prefix string) bool {
	for _, p := range scope {
		if n, ok := strings.CutSuffix(p, ".*"); ok && strings.HasPrefix(prefix, n+".") {
			return true
		}
	}
	return false
}

// mint makes an enrollment token.
func (e *enroller) mint(prefix string, facets []string, uses int, ttl time.Duration, slice string) (string, time.Time, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	tok := "sen_" + hex.EncodeToString(raw)
	exp := e.h.clock.Now().Add(ttl)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.st.Tokens[tokenHash(tok)] = &enrollToken{Prefix: prefix, Facets: facets, Uses: uses, Expires: exp, Slice: slice}
	return tok, exp, e.saveLocked()
}

// MintEnrollToken makes an enrollment token for node IDs starting with
// prefix, good for uses requests within ttl (as Enroll.mintToken). It
// fails when enrollment is off.
func (h *Hub) MintEnrollToken(prefix string, facets []string, uses int, ttl time.Duration) (string, time.Time, error) {
	if h.enr == nil {
		return "", time.Time{}, errors.New("hub: enrollment is off")
	}
	if uses <= 0 {
		uses = 1
	}
	return h.enr.mint(prefix, facets, uses, ttl, "")
}

// EnrolledNodes returns the nodes enrollment adopted: node ID -> the name of
// the hub secret holding its link credential.
func (h *Hub) EnrolledNodes() map[string]string {
	out := map[string]string{}
	if h.enr == nil {
		return out
	}
	h.enr.mu.Lock()
	defer h.enr.mu.Unlock()
	for fp, id := range h.enr.st.Adopted {
		out[id] = secretFor(fp)
	}
	return out
}

// request answers Enroll.request: approved at once for a known key or a
// matching token, otherwise pending until an administrator decides.
func (e *enroller) request(ctx context.Context, c *session.ServerCall) (any, error) {
	var fp string
	for _, a := range callActors(ctx) {
		if f := keyauth.FingerprintOf(a.Principal); f != "" {
			fp = f
		}
	}
	if fp == "" {
		return nil, &session.Error{Code: status.PermissionDenied, Message: "enrollment needs a key sign-in (the \"key\" scheme)"}
	}
	in, err := c.Input()
	if err != nil {
		return nil, err
	}
	s, _ := in.(value.Struct)
	nodeID, _ := s[0].(string)
	facets := strList(s[1])
	tok, _ := s[2].(string)
	desc, _ := s[3].(string)
	if !names.IsNodeID(nodeID) {
		return nil, badInput(fmt.Sprintf("%q is not a valid node ID", nodeID))
	}
	send := func(state, reason string) error {
		u := value.Struct{0: state, 1: nodeID}
		if reason != "" {
			u[3] = reason
		}
		if state == EnrollApproved {
			e.mu.Lock()
			id := e.st.Adopted[fp]
			e.mu.Unlock()
			u[1] = id
			cred, ok := e.credential(fp)
			if !ok {
				return &session.Error{Code: status.Internal, Message: "the adopted node's credential is missing"}
			}
			u[2] = string(cred)
		}
		return c.Send(ctx, u)
	}
	now := e.h.clock.Now()
	e.mu.Lock()
	e.expireLocked(now)
	if _, ok := e.st.Adopted[fp]; ok {
		e.mu.Unlock()
		return nil, send(EnrollApproved, "")
	}
	if r, ok := e.st.Rejected[fp]; ok {
		e.mu.Unlock()
		return nil, send(EnrollRejected, r)
	}
	if tok != "" {
		t := e.st.Tokens[tokenHash(tok)]
		switch {
		case t == nil:
			e.mu.Unlock()
			return nil, send(EnrollRejected, "the enrollment token is unknown or used up")
		case !strings.HasPrefix(nodeID, t.Prefix):
			e.mu.Unlock()
			return nil, send(EnrollRejected, fmt.Sprintf("the enrollment token is for node IDs starting with %q", t.Prefix))
		case !subset(facets, t.Facets):
			e.mu.Unlock()
			return nil, send(EnrollRejected, "the enrollment token does not cover those facets")
		}
		t.Uses--
		slice := t.Slice
		_ = e.saveLocked()
		e.mu.Unlock()
		adopt := func() error { return e.adopt(ctx, fp, nodeID) }
		if slice != "" {
			adopt = func() error { return e.adoptInSlice(ctx, fp, nodeID, slice) }
		}
		if err := adopt(); err != nil {
			return nil, send(EnrollRejected, err.Error())
		}
		return nil, send(EnrollApproved, "")
	}
	if e.st.Pending[fp] == nil && len(e.st.Pending) >= e.o.MaxPending {
		e.mu.Unlock()
		return nil, &session.Error{Code: status.ResourceExhausted, Message: "too many waiting enrollment requests"}
	}
	p := &EnrollRequest{Fingerprint: fp, NodeID: nodeID, Facets: facets, Description: desc, Since: now}
	if old := e.st.Pending[fp]; old != nil {
		p.Since = old.Since
	}
	e.st.Pending[fp] = p
	_ = e.saveLocked()
	w := make(chan struct{})
	e.sub[fp] = append(e.sub[fp], w)
	e.mu.Unlock()
	if e.o.OnRequest != nil {
		e.o.OnRequest(*p)
	}
	if err := send(EnrollPending, ""); err != nil {
		return nil, err
	}
	select {
	case <-w:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	e.mu.Lock()
	_, adopted := e.st.Adopted[fp]
	reason := e.st.Rejected[fp]
	e.mu.Unlock()
	if adopted {
		return nil, send(EnrollApproved, "")
	}
	return nil, send(EnrollRejected, reason)
}
