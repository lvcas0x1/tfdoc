package check

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

var (
	headingNumber = regexp.MustCompile(`^\d+(\.\d+)*\.?\s*`)
	adrID         = regexp.MustCompile(`ADR-[A-Za-z0-9_-]+-\d+`)
	isoDate       = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	// productNames are service names whose digits are part of the name.
	productNames = regexp.MustCompile(`Route 53`)
)

// bareValues reports numbers and known fact string values in prose that are
// not inside a fact link (design D6). Heading numbers, ADR IDs, ISO dates,
// product names such as Route 53, and config allow patterns are exempt.
func (c *docChecker) bareValues() {
	known := knownStrings(c.in.Facts)
	for _, t := range c.in.Doc.Texts {
		s := Normalize(t.Text)
		if t.InHeading {
			s = headingNumber.ReplaceAllString(s, "")
		}
		s = blank(s, adrID)
		s = blank(s, isoDate)
		s = blank(s, productNames)
		for _, re := range c.in.Allow {
			s = blank(s, re)
		}
		chapter := ""
		if t.Chapter >= 0 {
			chapter = c.chapters[t.Chapter]
		}
		for _, n := range standaloneNumbers(s) {
			c.add(Error, Agent, CheckBareValue, chapter, t.Line, "%q is a value without a fact link; link it to its fact or rephrase", n)
		}
		for _, v := range known {
			if strings.Contains(s, v) {
				c.add(Error, Agent, CheckBareValue, chapter, t.Line, "%q is a Terraform value without a fact link", v)
			}
		}
	}
}

// blank replaces matches with spaces so they are ignored but offsets stay.
func blank(s string, re *regexp.Regexp) string {
	return re.ReplaceAllStringFunc(s, func(m string) string { return strings.Repeat(" ", len(m)) })
}

// standaloneNumbers returns numbers that are not part of an identifier such
// as S3, EC2, or us-east-1.
func standaloneNumbers(s string) []string {
	var out []string
	r := []rune(s)
	for i := 0; i < len(r); {
		if !unicode.IsDigit(r[i]) || r[i] > unicode.MaxASCII {
			i++
			continue
		}
		j := i
		for j < len(r) && (r[j] >= '0' && r[j] <= '9' || r[j] == '.' && j+1 < len(r) && r[j+1] >= '0' && r[j+1] <= '9') {
			j++
		}
		prevIdent := i > 0 && isIdent(r[i-1])
		nextIdent := j < len(r) && (isASCIILetter(r[j]) || r[j] == '_')
		if !prevIdent && !nextIdent {
			out = append(out, string(r[i:j]))
		}
		i = j
	}
	return out
}

func isASCIILetter(c rune) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func isIdent(c rune) bool {
	return isASCIILetter(c) || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == '/' || c == ':'
}

// knownStrings returns distinctive string fact values (4+ characters) that
// must not appear in prose outside a link.
func knownStrings(facts map[string]map[string]config.Fact) []string {
	seen := map[string]bool{}
	for _, ch := range facts {
		for _, f := range ch {
			if s, ok := f.Value.(string); ok && len(s) >= 4 {
				seen[Normalize(s)] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
