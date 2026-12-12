package terraform

import (
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// comments indexes the comments of one file by the line they describe:
// trailing comments by their own line, and runs of comment-only lines by the
// line that follows them.
type comments struct {
	trailing map[int]string
	above    map[int]string
}

// lexComments extracts comments with hclsyntax.LexConfig, which returns them
// as TokenComment tokens with positions.
func lexComments(src []byte, filename string) comments {
	c := comments{trailing: map[int]string{}, above: map[int]string{}}
	tokens, _ := hclsyntax.LexConfig(src, filename, hcl.InitialPos)
	codeOnLine := map[int]bool{}
	for _, t := range tokens {
		switch t.Type {
		case hclsyntax.TokenComment, hclsyntax.TokenNewline, hclsyntax.TokenEOF:
		default:
			codeOnLine[t.Range.Start.Line] = true
		}
	}
	var run []string
	runEnd := 0
	flush := func() {
		if len(run) > 0 {
			c.above[runEnd+1] = strings.Join(run, " ")
		}
		run, runEnd = nil, 0
	}
	for _, t := range tokens {
		if t.Type != hclsyntax.TokenComment {
			continue
		}
		text := commentText(string(t.Bytes))
		line := t.Range.Start.Line
		if codeOnLine[line] {
			c.trailing[line] = text
			continue
		}
		if runEnd != 0 && line != runEnd+1 {
			flush()
		}
		if text != "" {
			run = append(run, text)
		}
		// A comment token for "# ..." includes its newline, so it ends on the
		// next line; use the last line that holds comment text.
		end := t.Range.End.Line
		if t.Range.End.Column == 1 && end > line {
			end--
		}
		runEnd = end
	}
	flush()
	return c
}

func commentText(raw string) string {
	s := strings.TrimSpace(raw)
	switch {
	case strings.HasPrefix(s, "/*"):
		s = strings.TrimSuffix(strings.TrimPrefix(s, "/*"), "*/")
	case strings.HasPrefix(s, "//"):
		s = strings.TrimPrefix(s, "//")
	case strings.HasPrefix(s, "#"):
		s = strings.TrimPrefix(s, "#")
	}
	return strings.Join(strings.Fields(s), " ")
}

// note returns the comment for an attribute starting at line: the trailing
// comment on that line, otherwise the comment lines directly above it.
func (c comments) note(line int) string {
	if t, ok := c.trailing[line]; ok && t != "" {
		return t
	}
	return c.above[line]
}
