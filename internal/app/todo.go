package app

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/check"
	"github.com/lvcas0x1/tfdoc/internal/lock"
)

// TodoResult lists the rewrite work for the agent.
type TodoResult struct {
	Items []TodoItem `json:"items"`
}

// TodoItem is one chapter (or document) to write or rewrite.
type TodoItem struct {
	Env     string        `json:"env"`
	Service string        `json:"service"`
	Chapter string        `json:"chapter,omitempty"` // empty for document-level work
	File    string        `json:"file"`
	Reasons []string      `json:"reasons"`
	Changes []lock.Change `json:"changes,omitempty"`
	// Group is shared by items in different environments with identical
	// changes, so the agent can write the text once and apply it to each.
	Group string `json:"group,omitempty"`
}

// Reasons.
const (
	ReasonMissing  = "missing"
	ReasonUnlocked = "never locked"
	ReasonStale    = "facts changed"
	ReasonFindings = "check errors"
)

// Todo lists every chapter that is missing, stale, never locked, or has
// agent-assigned errors.
func Todo(opts CheckOptions) (*TodoResult, error) {
	rep, ev, err := evaluate(opts)
	if err != nil {
		return nil, err
	}
	out := &TodoResult{Items: []TodoItem{}}
	if ev.project == nil {
		return nil, fmt.Errorf("%s", strings.Join(messages(rep.Findings), "; "))
	}
	errs := map[string][]string{} // chapter key or file -> messages
	for _, f := range rep.Findings {
		if f.Severity != check.Error || f.Assignee != check.Agent || f.Check == check.CheckStale || f.Check == check.CheckDocument {
			continue
		}
		key := f.File
		if f.Chapter != "" {
			key = lock.Key(f.Env, f.Service, f.Chapter)
		}
		errs[key] = append(errs[key], fmt.Sprintf("%s: %s", f.Check, f.Message))
	}
	sections := ev.project.Sections
	for _, d := range ev.docs {
		if d.doc == nil {
			for _, ch := range sections.Chapters {
				out.Items = append(out.Items, TodoItem{Env: d.env, Service: d.service, Chapter: ch.ID, File: d.file, Reasons: []string{ReasonMissing}})
			}
			continue
		}
		if msgs := errs[d.file]; len(msgs) > 0 {
			out.Items = append(out.Items, TodoItem{Env: d.env, Service: d.service, File: d.file, Reasons: msgs})
		}
		lines := d.chapterLines(sections)
		for _, ch := range sections.Chapters {
			key := lock.Key(d.env, d.service, ch.ID)
			item := TodoItem{Env: d.env, Service: d.service, Chapter: ch.ID, File: d.file}
			if _, present := lines[ch.ID]; !present {
				item.Reasons = append(item.Reasons, ReasonMissing)
			} else if entry, ok := ev.lock.Chapters[key]; !ok {
				item.Reasons = append(item.Reasons, ReasonUnlocked)
			} else if entry.Hash != lock.Hash(d.lockInput(ch)) {
				item.Reasons = append(item.Reasons, ReasonStale)
				item.Changes = lock.Diff(entry.Facts, d.facts[ch.ID])
			}
			if msgs := errs[key]; len(msgs) > 0 {
				item.Reasons = append(item.Reasons, msgs...)
			}
			if len(item.Reasons) > 0 {
				out.Items = append(out.Items, item)
			}
		}
	}
	assignGroups(out.Items)
	return out, nil
}

// assignGroups gives items in different environments with the same service,
// chapter, and changes a shared group ID.
func assignGroups(items []TodoItem) {
	byKey := map[string][]int{}
	var keys []string
	for i, it := range items {
		if len(it.Changes) == 0 {
			continue
		}
		k := it.Service + "/" + it.Chapter + "/" + changeSignature(it.Changes)
		if _, seen := byKey[k]; !seen {
			keys = append(keys, k)
		}
		byKey[k] = append(byKey[k], i)
	}
	sort.Strings(keys)
	n := 0
	for _, k := range keys {
		idx := byKey[k]
		if len(idx) < 2 {
			continue
		}
		n++
		for _, i := range idx {
			items[i].Group = fmt.Sprintf("g%d", n)
		}
	}
}

// changeSignature describes changes by base fact name (without instance
// suffixes) and old/new values, deduplicated, so prod with two buckets and
// stg with one bucket share a signature for the same change.
func changeSignature(cs []lock.Change) string {
	seen := map[string]bool{}
	var parts []string
	for _, c := range cs {
		base, _, _ := strings.Cut(c.Fact, "__")
		b, _ := json.Marshal([]any{base, c.Old, c.New})
		if !seen[string(b)] {
			seen[string(b)] = true
			parts = append(parts, string(b))
		}
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}
