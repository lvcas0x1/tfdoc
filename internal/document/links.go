// Package document parses tfdoc design documents with goldmark (design D5).
package document

import (
	"bytes"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// Link title prefixes.
const (
	FactPrefix     = "tf:"
	DeclaredPrefix = "decl:"
)

// Link is an inline link whose title is a fact or declared-value ID.
type Link struct {
	Title     string // e.g. tf:backup_restore.noncurrent_days
	Text      string // link text as plain text
	Dest      string
	DestStart int // byte offsets of the destination in the source
	DestEnd   int
	TextStart int // byte offset of the first text byte
}

// ID returns the ID after the prefix and whether the link is a fact link.
func (l Link) FactID() (string, bool) {
	id, ok := strings.CutPrefix(l.Title, FactPrefix)
	return id, ok
}

var md = goldmark.New()

// Links returns the fact and declared-value links of src in source order.
// Reference-style links are not reported, because their destination lives
// elsewhere in the document.
func Links(src []byte) []Link {
	root := md.Parser().Parse(text.NewReader(src))
	var out []Link
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		l, ok := n.(*ast.Link)
		if !ok {
			return ast.WalkContinue, nil
		}
		title := string(l.Title)
		if !strings.HasPrefix(title, FactPrefix) && !strings.HasPrefix(title, DeclaredPrefix) {
			return ast.WalkSkipChildren, nil
		}
		start, stop, ok := textRange(l)
		if !ok {
			return ast.WalkSkipChildren, nil
		}
		ds, de, ok := destRange(src, stop)
		if !ok {
			return ast.WalkSkipChildren, nil
		}
		out = append(out, Link{
			Title:     title,
			Text:      plainText(l, src),
			Dest:      string(src[ds:de]),
			DestStart: ds,
			DestEnd:   de,
			TextStart: start,
		})
		return ast.WalkSkipChildren, nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].DestStart < out[j].DestStart })
	return out
}

// textRange returns the byte range covered by the link text segments.
func textRange(n ast.Node) (start, stop int, ok bool) {
	start = -1
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if t, isText := c.(*ast.Text); isText {
			if start < 0 || t.Segment.Start < start {
				start = t.Segment.Start
			}
			if t.Segment.Stop > stop {
				stop = t.Segment.Stop
			}
		}
		return ast.WalkContinue, nil
	})
	return start, stop, start >= 0
}

// destRange finds the destination after the link text that ends at textStop:
// the closing bracket, possibly after emphasis markers or a code span, then
// "(" and the destination.
func destRange(src []byte, textStop int) (int, int, bool) {
	i := bytes.IndexByte(src[textStop:], ']')
	if i < 0 {
		return 0, 0, false
	}
	i += textStop + 1
	if i >= len(src) || src[i] != '(' {
		return 0, 0, false // reference-style link
	}
	i++
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	if i < len(src) && src[i] == '<' {
		end := bytes.IndexByte(src[i+1:], '>')
		if end < 0 {
			return 0, 0, false
		}
		return i + 1, i + 1 + end, true
	}
	start, depth := i, 0
	for ; i < len(src); i++ {
		switch src[i] {
		case '\\':
			i++
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return start, i, true
			}
			depth--
		case ' ', '\t', '\n':
			return start, i, true
		}
	}
	return 0, 0, false
}

func plainText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			if t, ok := c.(*ast.Text); ok {
				b.Write(t.Segment.Value(src))
			}
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// RewriteDestinations replaces the destination of every fact link for which
// dest returns a new value. Only destination bytes change; everything else
// stays byte-identical. It reports whether anything changed.
func RewriteDestinations(src []byte, dest func(factID string) (string, bool)) ([]byte, bool) {
	links := Links(src)
	var out bytes.Buffer
	last, changed := 0, false
	for _, l := range links {
		id, ok := l.FactID()
		if !ok {
			continue
		}
		want, ok := dest(id)
		if !ok || want == l.Dest {
			continue
		}
		out.Write(src[last:l.DestStart])
		out.WriteString(want)
		last, changed = l.DestEnd, true
	}
	if !changed {
		return src, false
	}
	out.Write(src[last:])
	return out.Bytes(), true
}
