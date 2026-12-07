package upgrade

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"time"
)

// States of an upgrade.
const (
	Running    = "running"
	Restarting = "restarting"
	Done       = "done"
	RolledBack = "rolledBack"
	Failed     = "failed"
)

// State is how the last operation is. The unit writes it as root, in a directory the server's account cannot
// write, so the server only reports it.
type State struct {
	ID    string `json:"id"`
	State string `json:"state"`
	// Action is what it did: an upgrade when empty.
	Action  string    `json:"action,omitempty"`
	From    string    `json:"from"`
	To      string    `json:"to"`
	At      time.Time `json:"at"`
	Message string    `json:"message,omitempty"`
	Job     string    `json:"job,omitempty"`
	// Backup is the archive a backup wrote, or a restore put back.
	Backup *Backup `json:"backup,omitempty"`
}

// Backup is one backup archive.
type Backup struct {
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}

// Ended reports whether the operation is over: the server runs the release, or the program before, or an admin
// has to look.
func (s State) Ended() bool { return s.State == Done || s.State == RolledBack || s.State == Failed }

// Line is a line of the upgrade's log.
type Line struct {
	At    time.Time `json:"at"`
	Level string    `json:"level"`
	Text  string    `json:"text"`
}

// NewID makes a request's id.
func NewID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

var versionRE = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)

// ValidVersion reports whether s can name a release: v0.9.1, 0.9.1, 0.9.1-rc.1. The unit takes no other text from
// the request, so a request can only ask for a release of the release source.
func ValidVersion(s string) bool { return versionRE.MatchString(s) }

// ErrAsked is Ask's error when a request is waiting already.
var ErrAsked = errors.New("an upgrade is asked for already")

// maxRequest bounds the request file Take reads.
const maxRequest = 4096

// Ask puts a request, as JSON, where the upgrade unit finds it. The caller has checked it.
func (l Layout) Ask(request any) error {
	b, err := json.Marshal(request)
	if err != nil {
		return err
	}
	f := l.RequestFile()
	if _, err := os.Stat(f); err == nil {
		return ErrAsked
	}
	tmp := f + ".tmp"
	if err := os.WriteFile(tmp, b, 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, f)
}

// Withdraw removes a request that the unit did not take.
func (l Layout) Withdraw() { _ = os.Remove(l.RequestFile()) }

// Take is the unit's side: it reads the request into request, a pointer, and removes the file, so that the path
// unit does not start the unit again. The caller checks what it read.
func (l Layout) Take(request any) error {
	f := l.RequestFile()
	// Whatever it is, it goes, or the path unit would start the upgrade again and again. The directory is the
	// server account's: a link in it is removed, not followed.
	defer os.Remove(f)
	fd, err := os.OpenFile(f, os.O_RDONLY|noFollow, 0)
	if err != nil {
		return err
	}
	defer fd.Close()
	st, err := fd.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > maxRequest {
		return errors.New("the request is not a small regular file")
	}
	if err := json.NewDecoder(io.LimitReader(fd, maxRequest)).Decode(request); err != nil {
		return fmt.Errorf("the request: %w", err)
	}
	return nil
}

// State is the last operation's; nil when there was none.
func (l Layout) State() (*State, error) {
	b, err := os.ReadFile(l.StateFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", l.StateFile(), err)
	}
	return &s, nil
}

// WriteState records an operation's state for the server to read. Nothing is written without a Dir.
func (l Layout) WriteState(st State) error {
	if l.Dir == "" {
		return nil
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	// A reader never sees half of it.
	f := l.StateFile()
	tmp := f + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, f)
}

// Lines reads the log from byte offset from, and answers the lines and where to go on. A partly written line is
// left for the next time.
func (l Layout) Lines(from int64) ([]Line, int64, error) {
	f, err := os.Open(l.LogFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil, from, nil
	}
	if err != nil {
		return nil, from, err
	}
	defer f.Close()
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return nil, from, err
	}
	var out []Line
	r := bufio.NewReader(f)
	for {
		b, err := r.ReadBytes('\n')
		if err != nil {
			return out, from, nil
		}
		from += int64(len(b))
		var line Line
		if json.Unmarshal(b, &line) == nil {
			out = append(out, line)
		}
	}
}
