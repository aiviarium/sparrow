package agentsetup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// The kinds of path the manifest records.
const (
	KindGenerated = "generated"
	KindManaged   = "managed"
)

// FileEntry is one path the manifest records: what kind of file it is and
// the hash of what heron wrote. The fields are in key order.
type FileEntry struct {
	Hash string `json:"hash"`
	Kind string `json:"kind"`
}

// Manifest is `.agents/heron.json`: what `heron agents` last wrote and the
// choices it was run with.
type Manifest struct {
	Heron  string
	Agents []string
	Level  string
	Packs  []string
	// Profile is the profile the tree was read in, empty for the default.
	Profile string
	Files   map[string]FileEntry
	// Copies are folders an old manifest recorded as copied rather than
	// linked, where a platform doesn't allow symlinks. They are read and
	// left alone, never written.
	Copies []string
}

// ReadManifest reads dir's manifest, and reports whether it exists.
func ReadManifest(dir string) (*Manifest, bool, error) {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(ManifestPath)))
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, true, fmt.Errorf("%s: %w", ManifestPath, err)
	}
	if m.Files == nil {
		m.Files = map[string]FileEntry{}
	}
	return &m, true, nil
}

// UnmarshalJSON reads the manifest, accepting the older form whose `files`
// values were the managed entries' hashes alone.
func (m *Manifest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Heron   string                     `json:"heron"`
		Agents  []string                   `json:"agents"`
		Level   string                     `json:"level"`
		Packs   []string                   `json:"packs"`
		Profile string                     `json:"profile"`
		Files   map[string]json.RawMessage `json:"files"`
		Copies  []string                   `json:"copies"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	m.Heron, m.Agents, m.Level, m.Packs, m.Copies = raw.Heron, raw.Agents, raw.Level, raw.Packs, raw.Copies
	m.Profile = raw.Profile
	m.Files = map[string]FileEntry{}
	for p, r := range raw.Files {
		var e FileEntry
		if err := json.Unmarshal(r, &e); err == nil && e.Kind != "" {
			m.Files[p] = e
			continue
		}
		var h string
		if err := json.Unmarshal(r, &h); err != nil {
			return fmt.Errorf("files[%q]: %w", p, err)
		}
		m.Files[p] = FileEntry{Kind: KindManaged, Hash: h}
	}
	return nil
}

// Marshal writes the manifest with sorted keys, two-space indentation and a
// trailing newline.
func (m *Manifest) Marshal() ([]byte, error) {
	files := map[string]FileEntry{}
	for p, e := range m.Files {
		files[p] = e
	}
	v := map[string]any{
		"heron":  m.Heron,
		"agents": stringsOrEmpty(m.Agents),
		"level":  m.Level,
		"packs":  stringsOrEmpty(m.Packs),
		"files":  files,
	}
	if m.Profile != "" {
		v["profile"] = m.Profile
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// stringsOrEmpty is a list as JSON writes it: an empty array, never null.
func stringsOrEmpty(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// Hash is a file's content hash in the manifest's form.
func Hash(content []byte) string {
	sum := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// legacyManifests are the per-folder manifests an older heron wrote, with
// the folder they stand in. Each line is a path relative to that folder.
func legacyManifests(dir, skillsOut, workflowsOut string) []struct {
	At   string
	Name string
} {
	return []struct {
		At   string
		Name string
	}{
		{At: filepath.ToSlash(filepath.Join(skillsOut)), Name: SkillsManifest},
		{At: filepath.ToSlash(filepath.Join(workflowsOut)), Name: WorkflowManifest},
	}
}

// legacyPaths reads a legacy manifest's paths, joined with its folder, and
// reports whether the manifest exists.
func legacyPaths(dir, folder, name string) ([]string, bool) {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(folder), name))
	if err != nil {
		return nil, false
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.Contains(line, "..") {
			continue
		}
		out = append(out, path.Join(folder, line))
	}
	return out, true
}
