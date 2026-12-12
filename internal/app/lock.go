package app

import (
	"sort"

	"github.com/lvcas0x1/tfdoc/internal/check"
	"github.com/lvcas0x1/tfdoc/internal/lock"
)

// LockResult reports what tfdoc lock did.
type LockResult struct {
	Locked   []string        `json:"locked"`   // chapter keys locked by this run (new or changed)
	Unlocked []UnlockedEntry `json:"unlocked"` // chapters that could not be locked
	Changed  bool            `json:"changed"`  // whether lock.json changed
}

// UnlockedEntry is a chapter that has agent-assigned errors.
type UnlockedEntry struct {
	Key      string   `json:"key"`
	Findings []string `json:"findings"`
}

// Lock records the current facts of every chapter that has no
// agent-assigned error. Human-assigned findings (principle violations,
// unmapped attributes, pending approvals) do not block locking: the lock
// certifies that the prose matches the facts, and human decisions are
// tracked by their own findings (design D7).
func Lock(opts CheckOptions) (*LockResult, error) {
	rep, ev, err := evaluate(opts)
	if err != nil {
		return nil, err
	}
	out := &LockResult{Locked: []string{}, Unlocked: []UnlockedEntry{}}
	if ev.project == nil {
		out.Unlocked = append(out.Unlocked, UnlockedEntry{Key: "*", Findings: messages(rep.Findings)})
		return out, nil
	}
	blocking := map[string][]string{} // chapter key or file -> messages
	for _, f := range rep.Findings {
		if f.Severity != check.Error || f.Assignee != check.Agent || f.Check == check.CheckStale {
			continue
		}
		key := f.File
		if f.Chapter != "" {
			key = lock.Key(f.Env, f.Service, f.Chapter)
		}
		blocking[key] = append(blocking[key], f.Message)
	}
	current := map[string]bool{}
	sections := ev.project.Sections
	for _, d := range ev.docs {
		lines := d.chapterLines(sections)
		for _, ch := range sections.Chapters {
			key := lock.Key(d.env, d.service, ch.ID)
			current[key] = true
			if d.doc == nil {
				out.Unlocked = append(out.Unlocked, UnlockedEntry{Key: key, Findings: []string{"design document is missing"}})
				continue
			}
			if _, present := lines[ch.ID]; !present {
				out.Unlocked = append(out.Unlocked, UnlockedEntry{Key: key, Findings: []string{"chapter is missing from the document"}})
				continue
			}
			if msgs := append(blocking[d.file], blocking[key]...); len(msgs) > 0 {
				out.Unlocked = append(out.Unlocked, UnlockedEntry{Key: key, Findings: msgs})
				continue
			}
			in := d.lockInput(ch)
			entry := lock.Entry{Hash: lock.Hash(in), Facts: lock.Snapshot(in.Facts)}
			if old, ok := ev.lock.Chapters[key]; !ok || old.Hash != entry.Hash {
				out.Locked = append(out.Locked, key)
			}
			ev.lock.Chapters[key] = entry
		}
	}
	// Drop entries for chapters that no longer have facts or documents.
	for key := range ev.lock.Chapters {
		if !current[key] {
			delete(ev.lock.Chapters, key)
		}
	}
	ev.lock.Version = lock.Version
	if out.Changed, err = lock.Write(ev.project.path(LockPath), ev.lock); err != nil {
		return nil, err
	}
	sort.Strings(out.Locked)
	return out, nil
}

func messages(fs []check.Finding) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.Message)
	}
	return out
}
