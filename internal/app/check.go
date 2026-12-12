package app

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/check"
	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/document"
	"github.com/lvcas0x1/tfdoc/internal/facts"
	"github.com/lvcas0x1/tfdoc/internal/importer"
	"github.com/lvcas0x1/tfdoc/internal/lock"
	"github.com/lvcas0x1/tfdoc/internal/policy"
)

// CheckOptions select what tfdoc check verifies.
type CheckOptions struct {
	RepoRoot string
}

// Check runs every guardrail and returns the findings. Configuration that
// cannot be loaded is reported as a finding, not an error.
func Check(opts CheckOptions) (*check.Report, error) {
	rep, _, err := evaluate(opts)
	return rep, err
}

// evaluate runs every check and also returns the state that lock and todo
// build on.
func evaluate(opts CheckOptions) (*check.Report, *evaluation, error) {
	rep := &check.Report{}
	ev := &evaluation{}
	p, err := LoadProject(opts.RepoRoot, true)
	if err != nil {
		rep.Add(check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckConfig, Message: err.Error()})
		rep.Finish()
		return rep, ev, nil
	}
	ev.project = p
	if ev.lock, err = lock.Read(p.path(LockPath)); err != nil {
		rep.Add(check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckConfig, File: LockPath, Message: err.Error()})
		ev.lock, _ = lock.Read("")
	}
	allow, err := compileAllow(p.Config.BareValueAllow)
	if err != nil {
		rep.Add(check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckConfig, File: ConfigPath, Message: err.Error()})
	}
	labels := labelFunc(p.Mapping)
	ctx := context.Background()
	rules, err := policy.Load(ctx, p.path(RulesDir))
	if err != nil {
		rep.Add(check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckPrinciple, File: RulesDir, Message: err.Error()})
	}
	for _, env := range p.Config.Environments {
		ex, err := p.Extract(env, "")
		if err != nil {
			rep.Add(check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckConfig, Env: env.Name, Message: err.Error()})
			continue
		}
		for _, u := range ex.Facts.Unmapped {
			rep.Add(check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckUnmapped, Env: env.Name,
				File: strings.SplitN(u.Source, "#L", 2)[0], Line: lineOf(u.Source),
				Message: fmt.Sprintf("%s %s is neither mapped nor ignored in %s", u.Address, u.Path, MappingPath)})
		}
		names := make([]string, 0, len(ex.Facts.Services))
		for name := range ex.Facts.Services {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			svc := ex.Facts.Services[name]
			if ok, err := facts.IsCurrent(opts.RepoRoot, svc); err != nil {
				return nil, nil, err
			} else if !ok {
				rep.Add(check.Finding{Severity: check.Error, Assignee: check.Agent, Check: check.CheckFactsFile, Env: env.Name, Service: name,
					File: facts.FilePath(env.Name, name), Message: "facts file is out of date; run tfdoc scan"})
			}
			rep.Add(check.Comments(env.Name, name, facts.FilePath(env.Name, name), svc.Chapters)...)
			docRel := DocPath(env.Name, name)
			src, err := os.ReadFile(filepath.Join(opts.RepoRoot, filepath.FromSlash(docRel)))
			if os.IsNotExist(err) {
				rep.Add(check.Finding{Severity: check.Error, Assignee: check.Agent, Check: check.CheckDocument, Env: env.Name, Service: name,
					File: docRel, Message: "design document is missing; write it from tfdoc todo"})
				ev.docs = append(ev.docs, &docState{env: env.Name, service: name, file: docRel, facts: svc.Chapters, required: serviceRequired(p.Mapping, name)})
				continue
			}
			if err != nil {
				return nil, nil, err
			}
			doc := document.Parse(docRel, src)
			ds := &docState{env: env.Name, service: name, file: docRel, facts: svc.Chapters, required: serviceRequired(p.Mapping, name), doc: doc}
			ev.docs = append(ev.docs, ds)
			rep.Add(staleFindings(ds, p.Sections, ev.lock)...)
			msgs, err := rules.Evaluate(ctx, policy.NewInput(env.Name, name, svc.Chapters, doc.FrontMatter))
			if err != nil {
				rep.Add(check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckPrinciple, Env: env.Name, Service: name, File: docRel, Message: err.Error()})
			}
			for _, m := range msgs {
				rep.Add(check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckPrinciple, Env: env.Name, Service: name, File: docRel, Line: 1,
					Message: m + " (resolve with an ADR or a Terraform change)"})
			}
			rep.Add(check.Document(check.DocInput{
				Doc:           doc,
				File:          docRel,
				Env:           env.Name,
				Service:       name,
				Facts:         svc.Chapters,
				Sections:      p.Sections,
				Labels:        labels(name),
				NotApplicable: notApplicable(p.Mapping, name),
				Required:      serviceRequired(p.Mapping, name),
				Allow:         allow,
			})...)
		}
		rep.Add(orphans(opts.RepoRoot, env.Name, ex.Facts.Services)...)
	}
	rep.Add(importCheck(opts.RepoRoot, ev)...)
	rep.Finish()
	return rep, ev, nil
}

// importCheck reports unresolved import mismatches (human) and imported
// chapters already marked accepted (warning) while an import is in progress.
func importCheck(root string, ev *evaluation) []check.Finding {
	msgs, _ := importFindings(root)
	var out []check.Finding
	for _, m := range msgs {
		out = append(out, check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckImport, File: importer.ClaimsPath, Message: m})
	}
	claims, err := importer.ReadClaims(root)
	if err != nil {
		return out
	}
	seen := map[string]bool{}
	for _, c := range claims.Claims {
		if c.Disposition != importer.DispChapter {
			continue
		}
		key := lock.Key(c.Env, c.Service, c.Chapter)
		if seen[key] {
			continue
		}
		seen[key] = true
		for _, d := range ev.docs {
			if d.env == c.Env && d.service == c.Service && d.doc != nil && d.doc.FrontMatter != nil && d.doc.FrontMatter.Chapters[c.Chapter] == "accepted" {
				out = append(out, check.Finding{Severity: check.Warning, Assignee: check.Human, Check: check.CheckImport, Env: c.Env, Service: c.Service, Chapter: c.Chapter, File: d.file, Line: 1,
					Message: "chapter was written from imported content and is accepted; imported chapters start proposed or draft until a human reviews them"})
			}
		}
	}
	return out
}

func compileAllow(patterns []string) ([]*regexp.Regexp, error) {
	var out []*regexp.Regexp
	for _, pat := range patterns {
		re, err := regexp.Compile(pat)
		if err != nil {
			return out, fmt.Errorf("bare_value_allow pattern %q: %w", pat, err)
		}
		out = append(out, re)
	}
	return out, nil
}

// labelFunc returns, per service, the labels of each fact from the mapping.
func labelFunc(m *config.Mapping) func(service string) check.LabelFunc {
	return func(service string) check.LabelFunc {
		byFact := map[string]map[string]string{}
		for _, r := range m.Resources {
			if r.Service != service {
				continue
			}
			for _, a := range r.Attributes {
				if len(a.Labels) > 0 {
					byFact[a.Chapter+"."+a.Fact] = a.Labels
				}
			}
		}
		return func(chapter, fact string) map[string]string {
			base, _, _ := strings.Cut(fact, "__")
			if chapter == facts.SLAChapter && base == facts.FactPublished {
				return check.PublishedLabels
			}
			return byFact[chapter+"."+base]
		}
	}
}

func notApplicable(m *config.Mapping, service string) map[string]string {
	out := map[string]string{}
	for _, na := range m.NotApplicable {
		if na.Service == service {
			out[na.Chapter] = na.Reason
		}
	}
	return out
}

func serviceRequired(m *config.Mapping, service string) map[string][]string {
	out := map[string][]string{}
	for _, r := range m.RequiredFacts {
		if r.Service == service {
			out[r.Chapter] = append(out[r.Chapter], r.Facts...)
		}
	}
	return out
}

// orphans reports documents of an environment whose service has no facts.
func orphans(repoRoot, env string, services map[string]*facts.Service) []check.Finding {
	dir := path.Join("docs", "services", env)
	entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(dir)))
	if err != nil {
		return nil
	}
	var out []check.Finding
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".md")
		if !ok || e.IsDir() {
			continue
		}
		if _, has := services[name]; !has {
			out = append(out, check.Finding{Severity: check.Error, Assignee: check.Human, Check: check.CheckOrphan, Env: env, Service: name,
				File: path.Join(dir, e.Name()), Message: "no Terraform resources map to this service any more; decide whether to delete the document"})
		}
	}
	return out
}

func lineOf(source string) int {
	_, l, ok := strings.Cut(source, "#L")
	if !ok {
		return 0
	}
	n := 0
	fmt.Sscanf(l, "%d", &n)
	return n
}
