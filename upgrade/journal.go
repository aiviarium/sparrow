package upgrade

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// Journal records one operation's state and log where the server follows it.
type Journal struct {
	l    Layout
	log  func(level, text string)
	logf *os.File
	mu   sync.Mutex
	st   State
}

// OpenJournal starts the log of an operation that is in state st: the log file is made empty, and log, when it is
// not nil, is told each line as well. Without a Layout.Dir nothing is written. Close it when the operation ends.
func OpenJournal(l Layout, st State, log func(level, text string)) (*Journal, error) {
	j := &Journal{l: l, log: log, st: st}
	if l.Dir == "" {
		return j, nil
	}
	if err := os.MkdirAll(l.Dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(l.LogFile(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	j.logf = f
	return j, nil
}

// Close closes the log file.
func (j *Journal) Close() error {
	if j.logf == nil {
		return nil
	}
	return j.logf.Close()
}

// State is how the operation is.
func (j *Journal) State() State { return j.st }

// Logf adds a line to the log.
func (j *Journal) Logf(level, format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	if j.log != nil {
		j.log(level, text)
	}
	if j.logf != nil {
		b, _ := json.Marshal(Line{At: time.Now().UTC(), Level: level, Text: text})
		j.mu.Lock()
		_, _ = j.logf.Write(append(b, '\n'))
		j.mu.Unlock()
	}
}

// Set records the state, where the server reads it.
func (j *Journal) Set(state, message string) {
	j.st.State, j.st.Message, j.st.At = state, message, time.Now().UTC().Truncate(time.Millisecond)
	if err := j.l.WriteState(j.st); err != nil {
		j.Logf("error", "cannot record the state %s: %v", state, err)
	}
}

// Fail logs what went wrong, records it as the state, and answers the state.
func (j *Journal) Fail(state, format string, args ...any) State {
	msg := fmt.Sprintf(format, args...)
	j.Logf("error", "%s", msg)
	j.Set(state, msg)
	return j.st
}
