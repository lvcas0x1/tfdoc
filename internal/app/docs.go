package app

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/document"
)

// DocPath is the repository-relative path of a design document.
func DocPath(env, service string) string {
	return path.Join("docs", "services", env, service+".md")
}

// FactDest is the link destination of a fact as seen from the document at
// docPath: the SLA page URL, or the relative path and line anchor of the
// Terraform source.
func FactDest(docPath string, f config.Fact) string {
	if strings.HasPrefix(f.Source, "https://") || strings.HasPrefix(f.Source, "http://") {
		return f.Source
	}
	file, anchor, _ := strings.Cut(f.Source, "#")
	rel, err := filepath.Rel(filepath.FromSlash(path.Dir(docPath)), filepath.FromSlash(file))
	if err != nil {
		return f.Source
	}
	dest := filepath.ToSlash(rel)
	if anchor != "" {
		dest += "#" + anchor
	}
	return dest
}

// lookupFact resolves a fact ID (<chapter>.<fact>) in a facts map.
func lookupFact(chapters map[string]map[string]config.Fact, id string) (config.Fact, bool) {
	ch, name, ok := strings.Cut(id, ".")
	if !ok {
		return config.Fact{}, false
	}
	f, ok := chapters[ch][name]
	return f, ok
}

// rewriteDocLinks updates fact-link destinations in the document of one
// environment and service. It returns the document path when it changed.
func rewriteDocLinks(repoRoot, env, service string, chapters map[string]map[string]config.Fact) (string, error) {
	rel := DocPath(env, service)
	abs := filepath.Join(repoRoot, filepath.FromSlash(rel))
	src, err := os.ReadFile(abs)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	out, changed := document.RewriteDestinations(src, func(id string) (string, bool) {
		f, ok := lookupFact(chapters, id)
		if !ok {
			return "", false
		}
		return FactDest(rel, f), true
	})
	if !changed {
		return "", nil
	}
	return rel, os.WriteFile(abs, out, 0o644)
}
