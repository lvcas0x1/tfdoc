package app

import (
	"fmt"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/check"
	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/document"
	"github.com/lvcas0x1/tfdoc/internal/lock"
)

// evaluation is the state that check computes and lock and todo reuse.
type evaluation struct {
	project *Project
	lock    *lock.File
	docs    []*docState
}

// docState is one environment and service with its current facts and, when
// it exists, its parsed document.
type docState struct {
	env, service, file string
	facts              map[string]map[string]config.Fact
	required           map[string][]string // service-specific required facts per chapter
	doc                *document.Doc       // nil when the document is missing
}

// chapterLines maps chapter IDs present in the document to their heading
// line, matching headings to sections by title.
func (d *docState) chapterLines(sections *config.Sections) map[string]int {
	out := map[string]int{}
	if d.doc == nil {
		return out
	}
	byTitle := map[string]string{}
	for _, ch := range sections.Chapters {
		byTitle[ch.Title] = ch.ID
	}
	for _, c := range d.doc.Chapters {
		if id, ok := byTitle[c.Title]; ok {
			if _, dup := out[id]; !dup {
				out[id] = c.Line
			}
		}
	}
	return out
}

// lockInput is the hash input of one chapter: its facts, the declared values
// linked in it, and its required facts (sections.yaml plus the service's
// required facts from the mapping).
func (d *docState) lockInput(ch config.Chapter) lock.Input {
	req := append(append([]string(nil), ch.RequiredFacts...), d.required[ch.ID]...)
	in := lock.Input{Facts: d.facts[ch.ID], Declared: map[string]any{}, RequiredFacts: req}
	if d.doc == nil || d.doc.FrontMatter == nil {
		return in
	}
	for _, l := range d.doc.Links {
		key, ok := strings.CutPrefix(l.Title, document.DeclaredPrefix)
		if !ok || l.Chapter < 0 || d.doc.Chapters[l.Chapter].Title != ch.Title {
			continue
		}
		if v, ok := d.doc.FrontMatter.Declared[key]; ok {
			in.Declared[key] = v
		}
	}
	return in
}

// staleFindings reports chapters whose lock entry is missing or was taken
// against different facts.
func staleFindings(d *docState, sections *config.Sections, lf *lock.File) []check.Finding {
	if d.doc == nil || d.doc.FrontErr != nil {
		return nil
	}
	lines := d.chapterLines(sections)
	var out []check.Finding
	for _, ch := range sections.Chapters {
		line, present := lines[ch.ID]
		if !present {
			continue // reported by the structure check
		}
		entry, ok := lf.Chapters[lock.Key(d.env, d.service, ch.ID)]
		hash := lock.Hash(d.lockInput(ch))
		msg := ""
		switch {
		case !ok:
			msg = "chapter has not been locked; run tfdoc lock once check passes"
		case entry.Hash != hash:
			msg = "facts changed since the chapter was last locked; rewrite it" + describeChanges(lock.Diff(entry.Facts, d.facts[ch.ID]))
		default:
			continue
		}
		out = append(out, check.Finding{Severity: check.Error, Assignee: check.Agent, Check: check.CheckStale,
			Env: d.env, Service: d.service, Chapter: ch.ID, File: d.file, Line: line, Message: msg})
	}
	return out
}

func describeChanges(cs []lock.Change) string {
	if len(cs) == 0 {
		return ""
	}
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, fmt.Sprintf("%s: %v -> %v", c.Fact, display(c.Old), display(c.New)))
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

func display(v any) any {
	if v == nil {
		return "(none)"
	}
	return v
}
