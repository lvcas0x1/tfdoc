package document

import (
	"bytes"
	"regexp"
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

// DecisionHeading is the ### heading that holds a chapter's decision records.
const DecisionHeading = "決定事項"

// Doc is a parsed design document. Offsets and lines refer to the whole file.
type Doc struct {
	Path        string
	FrontMatter *config.FrontMatter
	FrontErr    error // front matter missing or invalid
	Title       string
	Chapters    []*Chapter
	Links       []PosLink
	Texts       []Text
	lineStarts  []int
}

// Chapter is a ## section.
type Chapter struct {
	Heading string // heading text as written, e.g. "7. バックアップ・リストア"
	Title   string // heading text without the leading number
	Line    int
	Start   int // byte offset of the heading line
	End     int // byte offset where the next ## section (or the file) starts
	ADRs    []ADR
}

// ADR is a decision record under the chapter's decision heading.
type ADR struct {
	ID     string // e.g. ADR-s3-001
	Title  string
	Line   int
	Fields map[string]string // status, date, decision, reason
}

// PosLink is a fact or declared-value link with its position.
type PosLink struct {
	Link
	Line    int
	Chapter int // index into Chapters, -1 before the first chapter
}

// Text is a run of prose outside links, code spans, and code blocks.
// Adjacent text nodes (goldmark splits text at emphasis delimiters such as
// "_") are merged, so values like STANDARD_IA stay in one run.
type Text struct {
	Text      string
	Start     int
	End       int
	Line      int
	Chapter   int
	InHeading bool
}

var (
	numberPrefix = regexp.MustCompile(`^\d+(\.\d+)*\.?\s*`)
	adrHeading   = regexp.MustCompile(`^(ADR-[A-Za-z0-9_-]+-\d+)\s*:\s*(.*)$`)
)

// Parse parses a design document. A missing or invalid front matter is
// reported in FrontErr; the body is still parsed.
func Parse(path string, src []byte) *Doc {
	d := &Doc{Path: path, lineStarts: lineStarts(src)}
	body, offset := splitFrontMatter(d, src)
	root := md.Parser().Parse(text.NewReader(body))

	chapter := -1
	inDecisions := false
	var lastADR *ADR
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		switch b := n.(type) {
		case *ast.Heading:
			title := strings.TrimSpace(plainText(b, body))
			start := offset + lineStartOf(body, headingStart(b, body))
			switch b.Level {
			case 1:
				if d.Title == "" {
					d.Title = title
				}
			case 2:
				if chapter >= 0 {
					d.Chapters[chapter].End = start
				}
				d.Chapters = append(d.Chapters, &Chapter{
					Heading: title,
					Title:   numberPrefix.ReplaceAllString(title, ""),
					Line:    d.Line(start),
					Start:   start,
				})
				chapter = len(d.Chapters) - 1
				inDecisions, lastADR = false, nil
			case 3:
				inDecisions = chapter >= 0 && title == DecisionHeading
				lastADR = nil
			case 4:
				lastADR = nil
				if inDecisions {
					if m := adrHeading.FindStringSubmatch(title); m != nil {
						c := d.Chapters[chapter]
						c.ADRs = append(c.ADRs, ADR{ID: m[1], Title: m[2], Line: d.Line(start), Fields: map[string]string{}})
						lastADR = &c.ADRs[len(c.ADRs)-1]
					}
				}
			}
		case *ast.List:
			if lastADR != nil {
				for it := b.FirstChild(); it != nil; it = it.NextSibling() {
					k, v, ok := strings.Cut(strings.TrimSpace(plainText(it, body)), ":")
					if ok {
						lastADR.Fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
					}
				}
			}
		}
		collect(d, n, body, offset, chapter)
	}
	if chapter >= 0 {
		d.Chapters[chapter].End = len(src)
	}
	for _, l := range Links(body) {
		l.DestStart += offset
		l.DestEnd += offset
		l.TextStart += offset
		d.Links = append(d.Links, PosLink{Link: l, Line: d.Line(l.TextStart), Chapter: d.ChapterAt(l.TextStart)})
	}
	return d
}

// collect records prose text runs of a top-level block.
func collect(d *Doc, block ast.Node, body []byte, offset, chapter int) {
	_, isHeading := block.(*ast.Heading)
	_ = ast.Walk(block, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := n.(type) {
		case *ast.Link, *ast.CodeSpan, *ast.AutoLink, *ast.RawHTML, *ast.Image:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			start, end := offset+t.Segment.Start, offset+t.Segment.Stop
			value := string(t.Segment.Value(body))
			if n := len(d.Texts); n > 0 && d.Texts[n-1].End == start && d.Texts[n-1].Chapter == chapter {
				d.Texts[n-1].Text += value
				d.Texts[n-1].End = end
				break
			}
			d.Texts = append(d.Texts, Text{
				Text:      value,
				Start:     start,
				End:       end,
				Line:      d.Line(start),
				Chapter:   chapter,
				InHeading: isHeading,
			})
		}
		return ast.WalkContinue, nil
	})
}

func headingStart(h *ast.Heading, body []byte) int {
	if h.Lines().Len() > 0 {
		return h.Lines().At(0).Start
	}
	// Empty heading: fall back to the first text segment, else 0.
	if s, _, ok := textRange(h); ok {
		return s
	}
	return 0
}

func lineStartOf(src []byte, off int) int {
	if off > len(src) {
		off = len(src)
	}
	return bytes.LastIndexByte(src[:off], '\n') + 1
}

// splitFrontMatter decodes a leading "---" YAML block and returns the body
// and its offset in src.
func splitFrontMatter(d *Doc, src []byte) ([]byte, int) {
	if !bytes.HasPrefix(src, []byte("---\n")) {
		d.FrontErr = errNoFrontMatter
		return src, 0
	}
	end := bytes.Index(src[4:], []byte("\n---\n"))
	if end < 0 {
		if bytes.HasSuffix(src, []byte("\n---")) {
			end = len(src) - 4 - 4
		} else {
			d.FrontErr = errNoFrontMatter
			return src, 0
		}
	}
	yamlPart := src[4 : 4+end+1]
	fm, err := config.Decode[config.FrontMatter](config.KindFrontMatter, d.Path+" (front matter)", yamlPart)
	d.FrontMatter, d.FrontErr = fm, err
	offset := 4 + end + len("\n---\n")
	if offset > len(src) {
		offset = len(src)
	}
	return src[offset:], offset
}

type docError string

func (e docError) Error() string { return string(e) }

const errNoFrontMatter = docError("missing front matter (a leading --- YAML block)")

func lineStarts(src []byte) []int {
	starts := []int{0}
	for i, b := range src {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// Line returns the 1-based line of a byte offset.
func (d *Doc) Line(off int) int {
	return sort.Search(len(d.lineStarts), func(i int) bool { return d.lineStarts[i] > off })
}

// ChapterAt returns the index of the chapter containing off, or -1.
func (d *Doc) ChapterAt(off int) int {
	for i, c := range d.Chapters {
		if off >= c.Start && off < c.End {
			return i
		}
	}
	return -1
}
