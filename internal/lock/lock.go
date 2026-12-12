// Package lock records which facts each chapter was last validated against
// (design D7), so a Terraform change marks only the affected chapters stale.
package lock

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

// Version of the lock file format.
const Version = 1

// File is .tfdoc/lock.json.
type File struct {
	Version  int              `json:"version"`
	Chapters map[string]Entry `json:"chapters"` // key: <env>/<service>/<chapter>
}

// Entry is the validated state of one chapter.
type Entry struct {
	Hash  string         `json:"hash"`
	Facts map[string]any `json:"facts"` // snapshot: fact name -> value, "(unknown)", or "(sensitive)"
}

// Snapshot markers for values that are not stored.
const (
	Unknown   = "(unknown)"
	Sensitive = "(sensitive)"
)

// Key builds the entry key of a chapter.
func Key(env, service, chapter string) string { return env + "/" + service + "/" + chapter }

// Input is what a chapter's hash covers: its facts (without source lines),
// the declared values it links, and the chapter's required facts.
type Input struct {
	Facts         map[string]config.Fact
	Declared      map[string]any
	RequiredFacts []string
}

// Snapshot returns the comparable values of the chapter's facts.
func Snapshot(facts map[string]config.Fact) map[string]any {
	out := map[string]any{}
	for name, f := range facts {
		switch {
		case f.Sensitive:
			out[name] = Sensitive
		case f.Status == "unknown":
			out[name] = Unknown
		default:
			out[name] = normalize(f.Value)
		}
	}
	return out
}

// normalize makes values compare equally before and after a JSON round trip.
func normalize(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

// Hash computes the chapter hash. Source locations are not part of it, so
// moving a value to another line does not make a chapter stale.
func Hash(in Input) string {
	req := append([]string(nil), in.RequiredFacts...)
	sort.Strings(req)
	payload := struct {
		Facts    map[string]any `json:"facts"`
		Declared map[string]any `json:"declared"`
		Required []string       `json:"required"`
	}{Snapshot(in.Facts), normalizeMap(in.Declared), req}
	b, _ := json.Marshal(payload) // map keys are sorted by encoding/json
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func normalizeMap(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		out[k] = normalize(v)
	}
	return out
}

// Read loads the lock file; a missing file is an empty lock.
func Read(path string) (*File, error) {
	f := &File{Version: Version, Chapters: map[string]Entry{}}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, f); err != nil {
		return nil, err
	}
	if f.Chapters == nil {
		f.Chapters = map[string]Entry{}
	}
	return f, nil
}

// Write saves the lock file with sorted keys and a trailing newline. It
// reports whether the content changed.
func Write(path string, f *File) (bool, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(f); err != nil {
		return false, err
	}
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, buf.Bytes()) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, buf.Bytes(), 0o644)
}

// Change is a fact whose value differs from the lock snapshot.
type Change struct {
	Fact string `json:"fact"`
	Old  any    `json:"old"`
	New  any    `json:"new"`
}

// Diff compares a snapshot with current facts; added and removed facts are
// changes with a nil old or new value.
func Diff(old map[string]any, current map[string]config.Fact) []Change {
	now := Snapshot(current)
	names := map[string]bool{}
	for n := range old {
		names[n] = true
	}
	for n := range now {
		names[n] = true
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	var out []Change
	for _, n := range sorted {
		o, okOld := old[n]
		c, okNew := now[n]
		if okOld && okNew && equal(o, c) {
			continue
		}
		out = append(out, Change{Fact: n, Old: o, New: c})
	}
	return out
}

func equal(a, b any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return bytes.Equal(ja, jb)
}
