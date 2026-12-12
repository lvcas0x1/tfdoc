// Package app holds the use cases shared by the CLI and the MCP server
// (design D19). Each use case returns a result that both render as JSON.
package app

import (
	"fmt"

	"github.com/lvcas0x1/tfdoc/internal/facts"
)

// ScanOptions select what tfdoc scan evaluates.
type ScanOptions struct {
	RepoRoot string
	Version  string // tfdoc version recorded in generated files
	Env      string // only this environment when set
	PlanJSON string // plan JSON for Env; overrides the environment's plan_json
}

// ScanResult reports what tfdoc scan did.
type ScanResult struct {
	Changed  []string            `json:"changed"`
	Unmapped []UnmappedAttr      `json:"unmapped"`
	Warnings []string            `json:"warnings"`
	Services map[string][]string `json:"services"` // environment -> services with facts
}

// UnmappedAttr is an attribute that the mapping neither classifies nor ignores.
type UnmappedAttr struct {
	Env     string `json:"env"`
	Address string `json:"address"`
	Path    string `json:"path"`
	Source  string `json:"source"`
}

// Scan extracts facts for every configured environment, writes the facts
// files, and updates fact-link destinations in existing documents.
func Scan(opts ScanOptions) (*ScanResult, error) {
	p, err := LoadProject(opts.RepoRoot, false)
	if err != nil {
		return nil, err
	}
	if opts.PlanJSON != "" && opts.Env == "" {
		return nil, fmt.Errorf("--plan-json requires --env, because a plan belongs to one environment")
	}
	out := &ScanResult{Changed: []string{}, Unmapped: []UnmappedAttr{}, Warnings: []string{}, Services: map[string][]string{}}
	matched := false
	for _, env := range p.Config.Environments {
		if opts.Env != "" && env.Name != opts.Env {
			continue
		}
		matched = true
		plan := ""
		if opts.Env != "" {
			plan = opts.PlanJSON
		}
		ex, err := p.Extract(env, plan)
		if err != nil {
			return nil, err
		}
		out.Warnings = append(out.Warnings, ex.Warnings...)
		for _, u := range ex.Facts.Unmapped {
			out.Unmapped = append(out.Unmapped, UnmappedAttr{Env: env.Name, Address: u.Address, Path: u.Path, Source: u.Source})
		}
		changed, err := facts.Write(opts.RepoRoot, opts.Version, ex.Facts.Services)
		if err != nil {
			return nil, err
		}
		out.Changed = append(out.Changed, changed...)
		for name, svc := range ex.Facts.Services {
			out.Services[env.Name] = append(out.Services[env.Name], name)
			doc, err := rewriteDocLinks(opts.RepoRoot, env.Name, name, svc.Chapters)
			if err != nil {
				return nil, err
			}
			if doc != "" {
				out.Changed = append(out.Changed, doc)
			}
		}
	}
	if opts.Env != "" && !matched {
		return nil, fmt.Errorf("environment %q is not in %s", opts.Env, ConfigPath)
	}
	for env := range out.Services {
		sortStrings(out.Services[env])
	}
	return out, nil
}
