// Package importer collects existing Markdown design documents and Terraform
// comments into an import bundle and verifies the agent's classification of
// them against the facts (doc-import spec, design D18).
package importer

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Paths of import files, relative to the repository root.
const (
	BundlePath = ".tfdoc/import/bundle.json"
	ClaimsPath = ".tfdoc/import/claims.yaml"
	ReportPath = ".tfdoc/import/report.md"
)

// Statement kinds.
const (
	KindHeading   = "heading"
	KindParagraph = "paragraph"
	KindListItem  = "list-item"
	KindTableRow  = "table-row"
	KindComment   = "terraform-comment"
)

// Statement is one unit of existing content the agent must classify.
type Statement struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Text      string `json:"text"`
	File      string `json:"file"`
	Line      int    `json:"line"`
	Address   string `json:"address,omitempty"`   // Terraform comments: resource address
	Attribute string `json:"attribute,omitempty"` // Terraform comments: attribute path
}

// Bundle is .tfdoc/import/bundle.json.
type Bundle struct {
	Version    int         `json:"version"`
	Sources    []string    `json:"sources"`
	Statements []Statement `json:"statements"`
}

var md = goldmark.New(goldmark.WithExtensions(extension.Table))

// CollectMarkdown splits a Markdown file into statements: headings,
// paragraphs, list items, and table rows (header row included).
func CollectMarkdown(file string, src []byte) []Statement {
	root := md.Parser().Parse(text.NewReader(src))
	starts := lineStarts(src)
	var out []Statement
	add := func(kind string, n ast.Node) {
		t := strings.Join(strings.Fields(nodeText(n, src)), " ")
		if t == "" {
			return
		}
		out = append(out, Statement{Kind: kind, Text: t, File: file, Line: lineOf(starts, firstOffset(n, src))})
	}
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.(type) {
		case *ast.Heading:
			add(KindHeading, n)
			return ast.WalkSkipChildren, nil
		case *ast.ListItem:
			// A list item's own text, without nested lists (they are items too).
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				if _, nested := c.(*ast.List); !nested {
					add(KindListItem, c)
				}
			}
			return ast.WalkContinue, nil
		case *extast.TableHeader, *extast.TableRow:
			add(KindTableRow, n)
			return ast.WalkSkipChildren, nil
		case *ast.Paragraph, *ast.TextBlock:
			if _, inItem := n.Parent().(*ast.ListItem); inItem {
				return ast.WalkSkipChildren, nil
			}
			add(KindParagraph, n)
			return ast.WalkSkipChildren, nil
		case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.HTMLBlock:
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return out
}

// nodeText joins the text of n; table cells are separated by " | ".
func nodeText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch x := c.(type) {
		case *extast.TableCell:
			if c.PreviousSibling() != nil {
				b.WriteString(" | ")
			}
		case *ast.Text:
			b.Write(x.Segment.Value(src))
			if x.SoftLineBreak() || x.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(x.Value)
		case *ast.CodeSpan:
			for cc := x.FirstChild(); cc != nil; cc = cc.NextSibling() {
				if t, ok := cc.(*ast.Text); ok {
					b.Write(t.Segment.Value(src))
				}
			}
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

func firstOffset(n ast.Node, src []byte) int {
	if n.Type() == ast.TypeBlock && n.Lines().Len() > 0 {
		return n.Lines().At(0).Start
	}
	off := -1
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || off >= 0 {
			return ast.WalkStop, nil
		}
		if t, ok := c.(*ast.Text); ok {
			off = t.Segment.Start
			return ast.WalkStop, nil
		}
		if c.Type() == ast.TypeBlock && c.Lines().Len() > 0 {
			off = c.Lines().At(0).Start
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	if off < 0 {
		return 0
	}
	return off
}

func lineStarts(src []byte) []int {
	out := []int{0}
	for i, b := range src {
		if b == '\n' {
			out = append(out, i+1)
		}
	}
	return out
}

func lineOf(starts []int, off int) int {
	return sort.Search(len(starts), func(i int) bool { return starts[i] > off })
}

// assignIDs gives each statement an ID from its file and a hash of its
// text; repeated text in the same file gets -2, -3, ... suffixes.
func assignIDs(stmts []Statement) {
	seen := map[string]int{}
	for i := range stmts {
		s := &stmts[i]
		sum := sha256.Sum256([]byte(s.Kind + "\x00" + s.Address + "\x00" + s.Attribute + "\x00" + s.Text))
		base := strings.TrimSuffix(path.Base(s.File), path.Ext(s.File))
		id := base + "-" + hex.EncodeToString(sum[:])[:8]
		seen[id]++
		if n := seen[id]; n > 1 {
			id = fmt.Sprintf("%s-%d", id, n)
		}
		s.ID = id
	}
}

// NewBundle builds a bundle with stable IDs.
func NewBundle(sources []string, stmts []Statement) *Bundle {
	assignIDs(stmts)
	if stmts == nil {
		stmts = []Statement{}
	}
	return &Bundle{Version: 1, Sources: sources, Statements: stmts}
}

// WriteBundle saves the bundle as indented JSON.
func WriteBundle(root string, b *Bundle) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(b); err != nil {
		return err
	}
	p := filepath.Join(root, filepath.FromSlash(BundlePath))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, buf.Bytes(), 0o644)
}

// ReadBundle loads the bundle.
func ReadBundle(root string) (*Bundle, error) {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(BundlePath)))
	if err != nil {
		return nil, err
	}
	var out Bundle
	return &out, json.Unmarshal(b, &out)
}
