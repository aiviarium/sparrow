// Package upgrade is what a server that upgrades itself shares with the others, without a shell on it. The
// server cannot replace its own program, so an admin's call has it put a request in a directory only it and root
// enter; a path unit of root's sees the request and starts the unit that runs Apply as root. Apply fetches the
// release itself from the release source, checks the program against the release's SHA256SUMS, keeps the one it
// replaces, restarts the units and puts the old program back when the new one does not come up healthy.
//
// The package holds what does not depend on the server: where the files are (Layout), asking and taking a request,
// the state and log the unit records for the server to report (State, Journal), and Apply. What differs between
// servers, such as the program's name, its units, what else is kept and put back, and how health is checked, comes
// in through Options.
package upgrade

import "path/filepath"

// Names of the files an upgrade keeps. RequestName is in Layout.RequestDir, the rest in Layout.Dir.
const (
	RequestName = "request.json"
	stateName   = "status.json"
	logName     = "upgrade.log"
	beforeName  = "before"
)

// Layout is where an upgrade's files are.
type Layout struct {
	// Binary is the program the units run, and Previous the one it replaced.
	Binary, Previous string
	// Dir is the upgrade's own directory, root's: its state and log, and what the last upgrade replaced.
	// RequestDir is where the server asks.
	Dir, RequestDir string
	// ServerFile is the server's configuration file, and UnitDir the systemd units.
	ServerFile, UnitDir string
	// Socket is the server's local socket.
	Socket string
}

// RequestFile is where a request waits for the unit.
func (l Layout) RequestFile() string { return filepath.Join(l.RequestDir, RequestName) }

// StateFile is the last upgrade's state, and LogFile its log.
func (l Layout) StateFile() string { return filepath.Join(l.Dir, stateName) }
func (l Layout) LogFile() string   { return filepath.Join(l.Dir, logName) }

// BeforeDir keeps what an upgrade replaces: the configuration file, the units, and whatever else the server
// needs back.
func (l Layout) BeforeDir() string { return filepath.Join(l.Dir, beforeName) }
