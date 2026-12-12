package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/importer"
	"github.com/lvcas0x1/tfdoc/internal/terraform"
)

// ImportCollectResult reports the written bundle.
type ImportCollectResult struct {
	File       string           `json:"file"`
	Statements int              `json:"statements"`
	Bundle     *importer.Bundle `json:"bundle"`
}

// ImportCollect reads the given Markdown files and every Terraform comment
// of the configured environments into .tfdoc/import/bundle.json.
func ImportCollect(root string, markdown []string) (*ImportCollectResult, error) {
	p, err := LoadProject(root, false)
	if err != nil {
		return nil, err
	}
	var stmts []importer.Statement
	for _, f := range markdown {
		rel := filepath.ToSlash(f)
		src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, importer.CollectMarkdown(rel, src)...)
	}
	comments, err := terraformComments(p)
	if err != nil {
		return nil, err
	}
	stmts = append(stmts, comments...)
	b := importer.NewBundle(markdown, stmts)
	if err := importer.WriteBundle(root, b); err != nil {
		return nil, err
	}
	return &ImportCollectResult{File: importer.BundlePath, Statements: len(b.Statements), Bundle: b}, nil
}

// terraformComments returns every comment in the configuration, attached to
// the resource attribute it describes when there is one.
func terraformComments(p *Project) ([]importer.Statement, error) {
	type attrRef struct{ address, path string }
	attached := map[string]attrRef{} // file:line -> first attribute on that line
	files := map[string]bool{}
	for _, env := range p.Config.Environments {
		res, err := terraform.Load(terraform.Env{RepoRoot: p.Root, Root: env.Root, Tfvars: env.Tfvars})
		if err != nil {
			return nil, err
		}
		for _, f := range res.Files {
			files[f] = true
		}
		for _, inst := range res.Instances {
			for _, a := range inst.Attrs {
				key := fmt.Sprintf("%s:%d", a.Range.Filename, a.Range.Start.Line)
				if _, ok := attached[key]; !ok {
					attached[key] = attrRef{inst.Address, a.Path}
				}
			}
		}
	}
	sorted := make([]string, 0, len(files))
	for f := range files {
		sorted = append(sorted, f)
	}
	sort.Strings(sorted)
	var out []importer.Statement
	for _, f := range sorted {
		cs, err := terraform.FileComments(p.Root, f)
		if err != nil {
			return nil, err
		}
		for _, c := range cs {
			s := importer.Statement{Kind: importer.KindComment, Text: c.Text, File: c.File, Line: c.Line}
			if ref, ok := attached[fmt.Sprintf("%s:%d", c.File, c.Describes)]; ok {
				s.Address, s.Attribute = ref.address, ref.path
			}
			out = append(out, s)
		}
	}
	return out, nil
}

// ImportVerifyResult reports verification and the written report.
type ImportVerifyResult struct {
	File   string           `json:"file"`
	Result *importer.Result `json:"result"`
}

// ImportVerify compares the claims with the facts and writes
// .tfdoc/import/report.md.
func ImportVerify(root string) (*ImportVerifyResult, error) {
	res, err := verifyImport(root)
	if err != nil {
		return nil, err
	}
	p := filepath.Join(root, filepath.FromSlash(importer.ReportPath))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(p, []byte(importer.Report(res)), 0o644); err != nil {
		return nil, err
	}
	return &ImportVerifyResult{File: importer.ReportPath, Result: res}, nil
}

// verifyImport runs verification without writing the report.
func verifyImport(root string) (*importer.Result, error) {
	p, err := LoadProject(root, false)
	if err != nil {
		return nil, err
	}
	bundle, err := importer.ReadBundle(root)
	if err != nil {
		return nil, fmt.Errorf("%s: %w (run tfdoc import collect first)", importer.BundlePath, err)
	}
	claims, err := importer.ReadClaims(root)
	if err != nil {
		return nil, err
	}
	cache := map[string]map[string]map[string]map[string]config.Fact{} // env -> service -> chapters
	factsOf := func(env, service string) map[string]map[string]config.Fact {
		if _, ok := cache[env]; !ok {
			cache[env] = map[string]map[string]map[string]config.Fact{}
			for _, e := range p.Config.Environments {
				if e.Name != env {
					continue
				}
				if ex, err := p.Extract(e, ""); err == nil {
					for name, svc := range ex.Facts.Services {
						cache[env][name] = svc.Chapters
					}
				}
			}
		}
		return cache[env][service]
	}
	lf := labelFunc(p.Mapping)
	labels := func(service, chapter, fact string) map[string]string { return lf(service)(chapter, fact) }
	return importer.Verify(bundle, claims, factsOf, labels), nil
}

// importFindings reports unresolved mismatches while an import is in
// progress (claims.yaml exists), assigned to a human.
func importFindings(root string) ([]string, error) {
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(importer.ClaimsPath))); err != nil {
		return nil, nil
	}
	res, err := verifyImport(root)
	if err != nil {
		return []string{err.Error()}, nil
	}
	var out []string
	for _, it := range res.UnresolvedMismatches() {
		out = append(out, fmt.Sprintf("%s (%s:%d) says %v but %s/%s %s is %v; record resolution: doc_wrong or terraform_wrong in %s",
			it.ID, it.File, it.Line, it.Claimed, it.Env, it.Service, it.Fact, it.Actual, importer.ClaimsPath))
	}
	if len(res.Unclassified) > 0 {
		out = append(out, fmt.Sprintf("%d imported statement(s) are not classified in %s: %s", len(res.Unclassified), importer.ClaimsPath, strings.Join(res.Unclassified, ", ")))
	}
	return out, nil
}
