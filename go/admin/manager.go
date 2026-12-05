package admin

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
)

// Applier switches the hub to a document (sparrow.hub_admin.configuration.applying). Apply is called
// once at start with the persisted document and then after every change,
// one call at a time, in revision order. It must return promptly and
// reconcile in the background; it may call Manager.NodeEvent, but no other
// Manager method.
type Applier interface {
	Apply(cfg *Config, revision uint64)
}

// Options configure a Manager.
type Options struct {
	Store *Store
	// Clock drives confirmation deadlines; nil is the wall clock.
	Clock session.Clock
	// Extension validates hub-specific extensions (see ValidateEnv); nil
	// supports none.
	Extension func(node, key string, value []byte) error
	// Lock is shared by all the managers of one hub. Commit, Confirm,
	// Rollback and the rollback at a deadline hold it around validating,
	// switching and Applier.Apply, so that one change of the hub's state is
	// made at a time. The Applier and the hooks below must not call a
	// Manager method that takes it. Nil gives the manager a lock of its own.
	Lock sync.Locker
	// Env supplies the hooks of document validation that depend on the
	// other documents of the hub (Slice, SliceDocs, ForeignSecretValues,
	// and an Extension that replaces Options.Extension). It is evaluated at
	// each validation, under Lock. The manager sets SecretExists and
	// SecretValue itself.
	Env func() ValidateEnv
	// OnConfirm is called, after Lock is released, whenever a revision
	// becomes confirmed: a commit without a confirmation window, a
	// confirm, or the next revision of a rollback.
	OnConfirm func(rev uint64)
	// WatchQueue is how many events a watcher may fall behind before it is
	// ended with resource_exhausted (sparrow.hub_admin.watching); default 256.
	WatchQueue int
	Logger     *slog.Logger
}

// Files of the data directory (sparrow.hub_admin.configuration.persistence).
const (
	fileState     = "state.cbor"   // [revision, document]: the last confirmed document
	fileHighWater = "highwater"    // the highest revision handed out
	filePending   = "pending.cbor" // [revision]: a commit is pending
	dirSecrets    = "secrets"
)

// Manager holds the administration state: the applied document and its
// revision, the pending commit, stored secrets, and watchers.
type Manager struct {
	o     Options
	store *Store
	clock session.Clock
	log   *slog.Logger

	lock    sync.Locker
	opMu    sync.Mutex // serializes changes of the applied document
	applier Applier

	mu           sync.Mutex
	rev          uint64
	doc          *Config
	state        RevisionState
	confirmedRev uint64
	confirmedDoc *Config // the rollback target while pending
	hw           uint64
	deadline     time.Time
	timer        session.Timer
	secrets      map[string][]byte
	nodes        map[string]NodeEvent
	watchers     map[*watcher]struct{}
	stopped      bool
}

// NewManager opens the persisted state. A commit that was pending when the
// hub stopped is rolled back: its rollback target becomes the next
// revision, already confirmed (sparrow.hub_admin.configuration.confirmation).
func NewManager(o Options) (*Manager, error) {
	if o.Store == nil {
		return nil, errors.New("admin: a Store is required")
	}
	if o.WatchQueue <= 0 {
		o.WatchQueue = 256
	}
	m := &Manager{o: o, store: o.Store, clock: o.Clock, log: o.Logger, lock: o.Lock, doc: EmptyConfig(), state: Confirmed,
		secrets: map[string][]byte{}, nodes: map[string]NodeEvent{}, watchers: map[*watcher]struct{}{}}
	if m.clock == nil {
		m.clock = session.RealClock{}
	}
	if m.lock == nil {
		m.lock = &sync.Mutex{}
	}
	if m.log == nil {
		m.log = slog.New(slog.DiscardHandler)
	}
	if err := m.load(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) load() error {
	s := m.store
	hasState := false
	if b, err := s.Read(fileState); err == nil {
		rev, doc, err := decodeState(b)
		if err != nil {
			return fmt.Errorf("admin: %s: %w", fileState, err)
		}
		m.rev, m.doc = rev, doc
		hasState = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	m.hw = m.rev
	if b, err := s.Read(fileHighWater); err == nil {
		hw, err := DecodeUint(b)
		if err != nil {
			return fmt.Errorf("admin: %s: %w", fileHighWater, err)
		}
		m.hw = max(hw, m.rev)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if !hasState && m.hw > 0 {
		// No document, but revisions were handed out (a slice whose removal
		// was confirmed): start empty at the highest, so that no revision
		// repeats (hub-admin slices, new_slice).
		m.rev, m.doc = m.hw, EmptyConfig()
	}
	m.confirmedRev, m.confirmedDoc = m.rev, m.doc
	names, err := s.List(dirSecrets)
	if err != nil {
		return err
	}
	for _, n := range names {
		v, err := s.Read(dirSecrets + "/" + n)
		if err != nil {
			return err
		}
		m.secrets[n] = v
	}
	if b, err := s.Read(filePending); err == nil {
		p, err := DecodeUint(b)
		if err == nil && p > m.rev {
			// Restart while a commit was pending: roll back (sparrow.hub_admin.configuration.confirmation).
			rev := m.hw + 1
			if err := m.persistHighWater(rev); err != nil {
				return err
			}
			if err := m.persistState(rev, m.doc); err != nil {
				return err
			}
			m.log.Info("rolled back a commit pending at restart", "pending", p, "revision", rev)
			m.rev, m.confirmedRev = rev, rev
		}
		if err := s.Remove(filePending); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func encodeState(rev uint64, doc *Config) []byte {
	b := cbor.AppendArrayHead(nil, 2)
	b = cbor.AppendUint(b, rev)
	return doc.AppendTo(b)
}

func decodeState(b []byte) (uint64, *Config, error) {
	var rev uint64
	var doc *Config
	err := decodeWith(b, func(r *dec) {
		if r.array() != 2 && r.err == nil {
			r.fail("state is [revision, document]")
			return
		}
		rev = r.uint()
		doc = r.config()
	})
	return rev, doc, err
}

func (m *Manager) persistHighWater(hw uint64) error {
	if err := m.store.Write(fileHighWater, cbor.AppendUint(nil, hw)); err != nil {
		return err
	}
	m.hw = hw
	return nil
}

func (m *Manager) persistState(rev uint64, doc *Config) error {
	return m.store.Write(fileState, encodeState(rev, doc))
}

// Start applies the current document and makes the manager call a on every
// later change.
func (m *Manager) Start(a Applier) {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	m.mu.Lock()
	m.applier = a
	doc, rev := m.doc, m.rev
	m.mu.Unlock()
	a.Apply(doc.Clone(), rev)
}

func (m *Manager) apply(doc *Config, rev uint64) {
	if m.applier != nil {
		m.applier.Apply(doc.Clone(), rev)
	}
}

// Applied returns the applied revision, document and state.
func (m *Manager) Applied() (uint64, *Config, RevisionState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rev, m.doc.Clone(), m.state
}

// HighWater returns the highest revision handed out.
func (m *Manager) HighWater() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.hw
}

// SecretValue returns a stored secret's value.
func (m *Manager) SecretValue(name string) ([]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.secrets[name]
	return v, ok
}

// env is evaluated under the lock.
func (m *Manager) env() ValidateEnv {
	var e ValidateEnv
	if m.o.Env != nil {
		e = m.o.Env()
	}
	e.SecretExists = func(n string) bool { _, ok := m.SecretValue(n); return ok }
	e.SecretValue = m.SecretValue
	if e.Extension == nil {
		e.Extension = m.o.Extension
	}
	return e
}

// ValidateDoc validates a document without the revision check.
func (m *Manager) ValidateDoc(c *Config) []Problem {
	m.lock.Lock()
	defer m.lock.Unlock()
	return m.validateLocked(c)
}

func (m *Manager) validateLocked(c *Config) []Problem { return Validate(c, m.env()) }

// RollbackTarget returns the confirmed document a pending revision would
// roll back to, and whether a revision is pending.
func (m *Manager) RollbackTarget() (*Config, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state != Pending {
		return nil, false
	}
	return m.confirmedDoc.Clone(), true
}

// Stop stops the confirmation timer and ends every watch with
// Error(unimplemented), as the removal of the manager's facet does. A
// stopped manager changes nothing more, and still answers Applied,
// RollbackTarget, SecretValue and the other reads.
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopped = true
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	for w := range m.watchers {
		delete(m.watchers, w)
		close(w.ch)
	}
}

// Stopped reports whether Stop was called.
func (m *Manager) Stopped() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stopped
}

func errStopped() error {
	return &session.Error{Code: status.Unimplemented, Message: "the facet was removed"}
}

// confirmed reports a revision that became confirmed, after the lock was
// released.
func (m *Manager) confirmed(rev uint64) {
	if m.o.OnConfirm != nil {
		m.o.OnConfirm(rev)
	}
}

func errAborted(msg string) error { return &session.Error{Code: status.Aborted, Message: msg} }
func errNotFound(n uint64) error {
	return &session.Error{Code: status.NotFound, Message: fmt.Sprintf("revision %d is not current", n)}
}

func (m *Manager) confirmInLocked() *uint64 {
	if m.state != Pending {
		return nil
	}
	left := m.deadline.Sub(m.clock.Now()).Milliseconds()
	if left < 0 {
		left = 0
	}
	v := uint64(left)
	return &v
}

// Get returns the applied snapshot.
func (m *Manager) Get() *Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return &Snapshot{Revision: m.rev, Config: m.doc.Clone(), State: m.state, ConfirmInMs: m.confirmInLocked()}
}

// Validate validates a document against the current revision: a stale
// base fails with aborted.
func (m *Manager) Validate(base uint64, c *Config) ([]Problem, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.mu.Lock()
	rev := m.rev
	m.mu.Unlock()
	if base != rev {
		return nil, errAborted(fmt.Sprintf("base revision %d is not current (%d)", base, rev))
	}
	return m.validateLocked(c), nil
}

// Commit validates and applies a document (sparrow.hub_admin.configuration, sparrow.hub_admin.configuration.applying and sparrow.hub_admin.configuration.confirmation).
func (m *Manager) Commit(req *CommitRequest) (uint64, error) {
	m.lock.Lock()
	rev, confirmed, err := m.commit(req)
	m.lock.Unlock()
	if confirmed {
		m.confirmed(rev)
	}
	return rev, err
}

func (m *Manager) commit(req *CommitRequest) (uint64, bool, error) {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return 0, false, errStopped()
	}
	if m.state != Pending && req.Config.Equal(m.doc) {
		rev := m.rev
		m.mu.Unlock()
		return rev, false, nil
	}
	if m.state == Pending {
		rev := m.rev
		m.mu.Unlock()
		return 0, false, errAborted(fmt.Sprintf("revision %d is pending confirmation", rev))
	}
	if req.Base != m.rev {
		rev := m.rev
		m.mu.Unlock()
		return 0, false, errAborted(fmt.Sprintf("base revision %d is not current (%d)", req.Base, rev))
	}
	m.mu.Unlock()
	if ps := m.validateLocked(req.Config); len(ps) > 0 {
		return 0, false, &session.Error{Code: status.FailedPrecondition, Message: fmt.Sprintf("the document is invalid: %d problem(s), first %v", len(ps), ps[0]), Details: ProblemsDetails(ps)}
	}
	doc := req.Config.Clone()
	m.mu.Lock()
	rev := m.hw + 1
	// The high-water mark is recorded before commit returns (sparrow.hub_admin.configuration.persistence).
	if err := m.persistHighWater(rev); err != nil {
		m.mu.Unlock()
		return 0, false, &session.Error{Code: status.Internal, Message: "cannot persist the revision: " + err.Error()}
	}
	if req.ConfirmWithinMs == 0 {
		if err := m.persistState(rev, doc); err != nil {
			m.mu.Unlock()
			return 0, false, &session.Error{Code: status.Internal, Message: "cannot persist the document: " + err.Error()}
		}
		m.rev, m.doc, m.state = rev, doc, Confirmed
		m.confirmedRev, m.confirmedDoc = rev, doc
		m.publishLocked(&Event{Revision: &RevisionEvent{Revision: rev, State: Confirmed}})
	} else {
		// A pending commit is never persisted as confirmed: only a marker,
		// so a restart rolls it back (sparrow.hub_admin.configuration.confirmation and sparrow.hub_admin.configuration.persistence).
		if err := m.store.Write(filePending, cbor.AppendUint(nil, rev)); err != nil {
			m.mu.Unlock()
			return 0, false, &session.Error{Code: status.Internal, Message: "cannot persist the pending marker: " + err.Error()}
		}
		m.rev, m.doc, m.state = rev, doc, Pending
		m.deadline = m.clock.Now().Add(time.Duration(req.ConfirmWithinMs) * time.Millisecond)
		m.timer = m.clock.AfterFunc(time.Duration(req.ConfirmWithinMs)*time.Millisecond, func() { m.deadlinePassed(rev) })
		m.publishLocked(&Event{Revision: &RevisionEvent{Revision: rev, State: Pending, ConfirmInMs: m.confirmInLocked()}})
	}
	m.mu.Unlock()
	m.apply(doc, rev)
	return rev, req.ConfirmWithinMs == 0, nil
}

func (m *Manager) deadlinePassed(rev uint64) {
	m.lock.Lock()
	nrev, ok := m.deadlineRollback(rev)
	m.lock.Unlock()
	if ok {
		m.confirmed(nrev)
	}
}

func (m *Manager) deadlineRollback(rev uint64) (uint64, bool) {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	m.mu.Lock()
	if m.stopped || m.rev != rev || m.state != Pending {
		m.mu.Unlock()
		return 0, false
	}
	doc, nrev, err := m.rollbackLocked()
	m.mu.Unlock()
	if err != nil {
		m.log.Error("rollback at the deadline failed", "err", err)
		return 0, false
	}
	m.log.Info("commit not confirmed in time: rolled back", "revision", rev, "new", nrev)
	m.apply(doc, nrev)
	return nrev, true
}

// rollbackLocked applies the rollback target as the next revision, already
// confirmed (sparrow.hub_admin.configuration.confirmation). mu and opMu are held.
func (m *Manager) rollbackLocked() (*Config, uint64, error) {
	pending := m.rev
	rev := m.hw + 1
	if err := m.persistHighWater(rev); err != nil {
		return nil, 0, err
	}
	if err := m.persistState(rev, m.confirmedDoc); err != nil {
		return nil, 0, err
	}
	if err := m.store.Remove(filePending); err != nil {
		return nil, 0, err
	}
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	m.rev, m.doc, m.state = rev, m.confirmedDoc, Confirmed
	m.confirmedRev = rev
	m.publishLocked(&Event{Revision: &RevisionEvent{Revision: pending, State: RolledBack}})
	m.publishLocked(&Event{Revision: &RevisionEvent{Revision: rev, State: Confirmed}})
	return m.doc, rev, nil
}

// Confirm confirms revision n (sparrow.hub_admin.configuration.confirmation).
func (m *Manager) Confirm(n uint64) error {
	m.lock.Lock()
	rev, confirmed, err := m.confirm(n)
	m.lock.Unlock()
	if confirmed {
		m.confirmed(rev)
	}
	return err
}

func (m *Manager) confirm(n uint64) (uint64, bool, error) {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return 0, false, errStopped()
	}
	if m.rev != n {
		m.mu.Unlock()
		return 0, false, errNotFound(n)
	}
	if m.state == Confirmed {
		m.mu.Unlock()
		return 0, false, nil
	}
	if !m.clock.Now().Before(m.deadline) {
		// The deadline has passed; its timer has not run yet. The hub
		// decides atomically at the deadline: roll back now.
		doc, nrev, err := m.rollbackLocked()
		m.mu.Unlock()
		if err == nil {
			m.apply(doc, nrev)
			return nrev, true, errNotFound(n)
		}
		return 0, false, errNotFound(n)
	}
	if err := m.persistState(n, m.doc); err != nil {
		m.mu.Unlock()
		return 0, false, &session.Error{Code: status.Internal, Message: "cannot persist the document: " + err.Error()}
	}
	if err := m.store.Remove(filePending); err != nil {
		m.log.Warn("cannot remove the pending marker", "err", err)
	}
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	m.state = Confirmed
	m.confirmedRev, m.confirmedDoc = n, m.doc
	m.publishLocked(&Event{Revision: &RevisionEvent{Revision: n, State: Confirmed}})
	m.mu.Unlock()
	return n, true, nil
}

// Rollback rolls the pending revision n back at once and returns the new
// revision (sparrow.hub_admin.configuration.confirmation).
func (m *Manager) Rollback(n uint64) (uint64, error) {
	m.lock.Lock()
	rev, err := m.rollback(n)
	m.lock.Unlock()
	if err == nil {
		m.confirmed(rev)
	}
	return rev, err
}

func (m *Manager) rollback(n uint64) (uint64, error) {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return 0, errStopped()
	}
	if m.rev != n || m.state != Pending {
		m.mu.Unlock()
		return 0, errNotFound(n)
	}
	doc, rev, err := m.rollbackLocked()
	m.mu.Unlock()
	if err != nil {
		return 0, &session.Error{Code: status.Internal, Message: "rollback failed: " + err.Error()}
	}
	m.apply(doc, rev)
	return rev, nil
}

// referencedLocked reports whether the applied document or, while a commit
// is pending, its rollback target refers to a secret (sparrow.hub_admin.configuration.secrets).
func (m *Manager) referencedLocked(secret string) bool {
	docs := []*Config{m.doc}
	if m.state == Pending {
		docs = append(docs, m.confirmedDoc)
	}
	for _, d := range docs {
		if References(d)[secret] {
			return true
		}
	}
	return false
}

// SetSecret stores a secret under a new name (sparrow.hub_admin.configuration.secrets).
func (m *Manager) SetSecret(name string, value []byte) error {
	if !ValidSecretName(name) {
		return &session.Error{Code: status.InvalidArgument, Message: fmt.Sprintf("secret name %q does not follow the node-ID grammar", name)}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.secrets[name]; ok {
		return &session.Error{Code: status.AlreadyExists, Message: fmt.Sprintf("secret %q exists; store a new name to rotate it", name)}
	}
	if err := m.store.Write(dirSecrets+"/"+name, value); err != nil {
		return &session.Error{Code: status.Internal, Message: err.Error()}
	}
	m.secrets[name] = append([]byte{}, value...)
	return nil
}

// DeleteSecret deletes a secret that nothing refers to.
func (m *Manager) DeleteSecret(name string) error {
	m.opMu.Lock() // not while a commit is being validated
	defer m.opMu.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.secrets[name]; !ok {
		return nil
	}
	if m.referencedLocked(name) {
		return &session.Error{Code: status.FailedPrecondition, Message: fmt.Sprintf("secret %q is still referenced", name)}
	}
	if err := m.store.Remove(dirSecrets + "/" + name); err != nil {
		return &session.Error{Code: status.Internal, Message: err.Error()}
	}
	delete(m.secrets, name)
	return nil
}

// ListSecrets returns the secret names.
func (m *Manager) ListSecrets() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.secrets))
	for n := range m.secrets {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// NodeEvent records a node's state and sends it to every watcher (section
// 4). A Removed node is reported once and forgotten.
func (m *Manager) NodeEvent(ev NodeEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if old, ok := m.nodes[ev.Node]; ok && old.State == ev.State && old.Revision == ev.Revision && old.Slice == ev.Slice && strPtrEq(old.Message, ev.Message) && slices.EqualFunc(old.Quarantined, ev.Quarantined, QuarantinedFacet.Equal) {
		return
	}
	if ev.State == Removed {
		// One removed event, and the node is not reported again (4).
		if _, ok := m.nodes[ev.Node]; !ok {
			return
		}
		delete(m.nodes, ev.Node)
	} else {
		cp := ev
		cp.Quarantined = append([]QuarantinedFacet(nil), ev.Quarantined...)
		m.nodes[ev.Node] = cp
	}
	e := ev
	e.Quarantined = append([]QuarantinedFacet(nil), ev.Quarantined...)
	m.publishLocked(&Event{Node: &e})
}

// NodeStates returns the last state of every node.
func (m *Manager) NodeStates() map[string]NodeEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]NodeEvent, len(m.nodes))
	for k, v := range m.nodes {
		v.Quarantined = append([]QuarantinedFacet(nil), v.Quarantined...)
		out[k] = v
	}
	return out
}

func strPtrEq(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// ---------------------------------------------------------------------------
// Watch
// ---------------------------------------------------------------------------

type watcher struct {
	ch     chan []byte
	lagged bool
	done   chan struct{}
}

// Watch subscribes to the event stream: the first event is a full
// Snapshot, followed by the current state of every node (so a new watcher
// knows them), then every RevisionEvent and NodeEvent in order. The
// returned channel is closed when the watcher falls more than WatchQueue
// events behind (lagged() then reports true) or cancel is called.
func (m *Manager) Watch() (events <-chan []byte, lagged func() bool, cancel func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w := &watcher{ch: make(chan []byte, m.o.WatchQueue+len(m.nodes)+1), done: make(chan struct{})}
	if m.stopped {
		close(w.ch)
		return w.ch, func() bool { return false }, func() {}
	}
	snap := &Event{Snapshot: &Snapshot{Revision: m.rev, Config: m.doc.Clone(), State: m.state, ConfirmInMs: m.confirmInLocked()}}
	w.ch <- snap.Encode()
	ids := make([]string, 0, len(m.nodes))
	for id := range m.nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		ev := m.nodes[id]
		w.ch <- (&Event{Node: &ev}).Encode()
	}
	m.watchers[w] = struct{}{}
	var once sync.Once
	cancel = func() {
		once.Do(func() {
			m.mu.Lock()
			if _, ok := m.watchers[w]; ok {
				delete(m.watchers, w)
				close(w.ch)
			}
			m.mu.Unlock()
		})
	}
	lagged = func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return w.lagged
	}
	return w.ch, lagged, cancel
}

func (m *Manager) publishLocked(e *Event) {
	b := e.Encode()
	for w := range m.watchers {
		select {
		case w.ch <- b:
		default:
			w.lagged = true
			delete(m.watchers, w)
			close(w.ch)
		}
	}
}

// Watchers returns the number of active watchers (for tests).
func (m *Manager) Watchers() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.watchers)
}
