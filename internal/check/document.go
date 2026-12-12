package check

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/document"
)

// LabelFunc returns the labels for a fact (chapter ID and fact name).
type LabelFunc func(chapter, fact string) map[string]string

// DocInput is everything the document checks need for one document.
type DocInput struct {
	Doc           *document.Doc
	File          string // repository-relative path
	Env, Service  string
	Facts         map[string]map[string]config.Fact // from the facts file
	Sections      *config.Sections
	Labels        LabelFunc
	NotApplicable map[string]string   // chapter ID -> reason
	Required      map[string][]string // chapter ID -> service-specific required facts
	Allow         []*regexp.Regexp    // bare-value exemptions
}

type docChecker struct {
	in       DocInput
	out      []Finding
	chapters map[int]string // doc chapter index -> chapter ID
}

var chapterStatus = map[string]bool{"accepted": true, "proposed": true, "draft": true}
var adrStatus = map[string]bool{"proposed": true, "accepted": true, "superseded": true}
var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Document runs every per-document check.
func Document(in DocInput) []Finding {
	c := &docChecker{in: in, chapters: map[int]string{}}
	c.frontMatter()
	c.structure()
	c.links()
	c.required()
	c.adrs()
	c.pending()
	c.bareValues()
	return c.out
}

func (c *docChecker) add(sev Severity, who Assignee, check, chapter string, line int, format string, args ...any) {
	c.out = append(c.out, Finding{
		Severity: sev, Assignee: who, Check: check,
		Env: c.in.Env, Service: c.in.Service, Chapter: chapter,
		File: c.in.File, Line: line, Message: fmt.Sprintf(format, args...),
	})
}

func (c *docChecker) frontMatter() {
	d := c.in.Doc
	if d.FrontErr != nil {
		c.add(Error, Agent, CheckFrontMatter, "", 1, "%v", d.FrontErr)
		return
	}
	fm := d.FrontMatter
	if fm.Env != c.in.Env || fm.Service != c.in.Service {
		c.add(Error, Agent, CheckFrontMatter, "", 1, "front matter says %s/%s but the file is for %s/%s", fm.Env, fm.Service, c.in.Env, c.in.Service)
	}
	for _, ch := range c.in.Sections.Chapters {
		st, ok := fm.Chapters[ch.ID]
		switch {
		case !ok:
			c.add(Error, Agent, CheckFrontMatter, ch.ID, 1, "front matter has no status for chapter %q", ch.ID)
		case !chapterStatus[st]:
			c.add(Error, Agent, CheckFrontMatter, ch.ID, 1, "chapter %q has invalid status %q", ch.ID, st)
		}
	}
}

// structure matches ## headings to sections.yaml by title, in order.
func (c *docChecker) structure() {
	d := c.in.Doc
	byTitle := map[string]int{}
	for i, ch := range c.in.Sections.Chapters {
		byTitle[ch.Title] = i
	}
	next := 0
	seen := map[int]bool{}
	for i, dc := range d.Chapters {
		idx, ok := byTitle[dc.Title]
		if !ok {
			c.add(Error, Agent, CheckStructure, "", dc.Line, "heading %q is not a chapter in %s; only the fixed chapters may use ##", dc.Heading, "sections.yaml")
			continue
		}
		id := c.in.Sections.Chapters[idx].ID
		if seen[idx] {
			c.add(Error, Agent, CheckStructure, id, dc.Line, "chapter %q appears more than once", dc.Title)
			continue
		}
		seen[idx] = true
		c.chapters[i] = id
		if idx < next {
			c.add(Error, Agent, CheckStructure, id, dc.Line, "chapter %q is out of order", dc.Title)
		}
		if idx >= next {
			next = idx + 1
		}
		if reason, na := c.in.NotApplicable[id]; na && !strings.Contains(chapterText(d, i), reason) {
			c.add(Error, Agent, CheckNotApplicable, id, dc.Line, "chapter %q is not applicable to %s; its body must state the reason %q", dc.Title, c.in.Service, reason)
		}
	}
	for i, ch := range c.in.Sections.Chapters {
		if !seen[i] {
			c.add(Error, Agent, CheckStructure, ch.ID, 0, "chapter %q (%s) is missing", ch.Title, ch.ID)
		}
	}
}

func chapterText(d *document.Doc, idx int) string {
	var b strings.Builder
	for _, t := range d.Texts {
		if t.Chapter == idx {
			b.WriteString(t.Text)
		}
	}
	return b.String()
}

func (c *docChecker) links() {
	d := c.in.Doc
	for _, l := range d.Links {
		chapter := c.chapters[l.Chapter]
		if key, ok := strings.CutPrefix(l.Title, document.DeclaredPrefix); ok {
			c.declared(l, chapter, key)
			continue
		}
		id, _ := l.FactID()
		chID, name, ok := strings.Cut(id, ".")
		if !ok {
			c.add(Error, Agent, CheckFactLink, chapter, l.Line, "fact ID %q must be <chapter>.<fact>", id)
			continue
		}
		f, exists := c.in.Facts[chID][name]
		if !exists {
			c.add(Error, Agent, CheckFactLink, chapter, l.Line, "fact %q does not exist in the facts of %s/%s", id, c.in.Env, c.in.Service)
			continue
		}
		if chapter != "" && chID != chapter {
			c.add(Error, Agent, CheckFactLink, chapter, l.Line, "fact %q belongs to chapter %q, not %q", id, chID, chapter)
		}
		switch {
		case f.Status == "unknown":
			c.add(Warning, Human, CheckUnknownFact, chapter, l.Line, "fact %q is unknown in Terraform, so %q is unverified", id, l.Text)
		case f.Sensitive:
			c.add(Warning, Human, CheckUnknownFact, chapter, l.Line, "fact %q is sensitive, so %q is unverified", id, l.Text)
		case !Matches(l.Text, f.Value, c.in.Labels(chID, name)):
			c.add(Error, Agent, CheckFactLink, chapter, l.Line, "link text %q does not match fact %q = %v", l.Text, id, f.Value)
		}
	}
}

func (c *docChecker) declared(l document.PosLink, chapter, key string) {
	fm := c.in.Doc.FrontMatter
	if fm == nil {
		return
	}
	v, ok := fm.Declared[key]
	if !ok {
		c.add(Error, Agent, CheckFactLink, chapter, l.Line, "declared value %q is not in the front matter", key)
		return
	}
	if !Matches(l.Text, normalizeYAMLNumber(v), nil) {
		c.add(Error, Agent, CheckFactLink, chapter, l.Line, "link text %q does not match declared %s = %v", l.Text, key, v)
	}
}

func normalizeYAMLNumber(v any) any {
	if f, ok := v.(float64); ok && f == float64(int64(f)) {
		return int64(f)
	}
	return v
}

// baseName strips an instance suffix: name__suffix -> name.
func baseName(name string) string {
	b, _, _ := strings.Cut(name, "__")
	return b
}

// required checks that every existing fact matching a required name is linked
// in its chapter.
func (c *docChecker) required() {
	linked := map[string]bool{}
	for _, l := range c.in.Doc.Links {
		if id, ok := l.FactID(); ok {
			linked[id] = true
		}
	}
	chapterLine := map[string]int{}
	for i, id := range c.chapters {
		chapterLine[id] = c.in.Doc.Chapters[i].Line
	}
	for _, ch := range c.in.Sections.Chapters {
		if _, na := c.in.NotApplicable[ch.ID]; na {
			continue
		}
		var missing []string
		reqs := append(append([]string(nil), ch.RequiredFacts...), c.in.Required[ch.ID]...)
		for _, req := range reqs {
			for name := range c.in.Facts[ch.ID] {
				if baseName(name) == req && !linked[ch.ID+"."+name] {
					missing = append(missing, ch.ID+"."+name)
				}
			}
		}
		sort.Strings(missing)
		for _, m := range missing {
			c.add(Error, Agent, CheckRequired, ch.ID, chapterLine[ch.ID], "required fact %q is not linked in chapter %q", m, ch.Title)
		}
	}
}

func (c *docChecker) adrs() {
	for i, dc := range c.in.Doc.Chapters {
		chapter := c.chapters[i]
		for _, a := range dc.ADRs {
			if st := a.Fields["status"]; !adrStatus[st] {
				c.add(Error, Agent, CheckADR, chapter, a.Line, "%s has status %q; use proposed, accepted, or superseded", a.ID, st)
			}
			if !dateRe.MatchString(a.Fields["date"]) {
				c.add(Error, Agent, CheckADR, chapter, a.Line, "%s needs a date in YYYY-MM-DD form", a.ID)
			}
			for _, k := range []string{"decision", "reason"} {
				if a.Fields[k] == "" {
					c.add(Error, Agent, CheckADR, chapter, a.Line, "%s has no %s", a.ID, k)
				}
			}
		}
	}
}

func (c *docChecker) pending() {
	fm := c.in.Doc.FrontMatter
	if fm == nil {
		return
	}
	lineOf := map[string]int{}
	for i, id := range c.chapters {
		lineOf[id] = c.in.Doc.Chapters[i].Line
	}
	for _, ch := range c.in.Sections.Chapters {
		if st := fm.Chapters[ch.ID]; st == "draft" || st == "proposed" {
			c.add(Warning, Human, CheckPending, ch.ID, lineOf[ch.ID], "chapter %q is %s and awaits human approval", ch.Title, st)
		}
	}
	for i, dc := range c.in.Doc.Chapters {
		for _, a := range dc.ADRs {
			if a.Fields["status"] == "proposed" {
				c.add(Warning, Human, CheckPending, c.chapters[i], a.Line, "%s is proposed and awaits human approval", a.ID)
			}
		}
	}
}
