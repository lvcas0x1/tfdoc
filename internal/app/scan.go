// Package app holds the use cases shared by the CLI and the MCP server
// (design D19). Each use case returns a result that both render as JSON.
package app

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/facts"
	"github.com/lvcas0x1/tfdoc/internal/terraform"
)

// Paths of tfdoc files, relative to the repository root.
const (
	ConfigPath  = ".tfdoc/config.yaml"
	MappingPath = ".tfdoc/mapping.yaml"
	SLAPath     = ".tfdoc/sla.yaml"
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

// Scan extracts facts for every configured environment and writes the facts files.
func Scan(opts ScanOptions) (*ScanResult, error) {
	cfg, err := config.LoadFile[config.Config](config.KindConfig, filepath.Join(opts.RepoRoot, ConfigPath))
	if err != nil {
		return nil, err
	}
	mapping, err := config.LoadFile[config.Mapping](config.KindMapping, filepath.Join(opts.RepoRoot, MappingPath))
	if err != nil {
		return nil, err
	}
	var catalog *config.SLACatalog
	if _, err := os.Stat(filepath.Join(opts.RepoRoot, SLAPath)); err == nil {
		if catalog, err = config.LoadFile[config.SLACatalog](config.KindSLA, filepath.Join(opts.RepoRoot, SLAPath)); err != nil {
			return nil, err
		}
	}
	if opts.PlanJSON != "" && opts.Env == "" {
		return nil, fmt.Errorf("--plan-json requires --env, because a plan belongs to one environment")
	}
	out := &ScanResult{Changed: []string{}, Unmapped: []UnmappedAttr{}, Warnings: []string{}, Services: map[string][]string{}}
	matched := false
	for _, env := range cfg.Environments {
		if opts.Env != "" && env.Name != opts.Env {
			continue
		}
		matched = true
		res, err := terraform.Load(terraform.Env{RepoRoot: opts.RepoRoot, Root: env.Root, Tfvars: env.Tfvars})
		if err != nil {
			return nil, fmt.Errorf("environment %s: %w", env.Name, err)
		}
		for _, w := range res.Warnings {
			out.Warnings = append(out.Warnings, env.Name+": "+w)
		}
		planPath := env.PlanJSON
		if opts.PlanJSON != "" {
			planPath = opts.PlanJSON
		}
		var plan *terraform.Plan
		if planPath != "" {
			if !filepath.IsAbs(planPath) {
				planPath = filepath.Join(opts.RepoRoot, planPath)
			}
			if plan, err = terraform.LoadPlan(planPath); err != nil {
				return nil, fmt.Errorf("environment %s: %w", env.Name, err)
			}
		}
		classified := facts.Classify(env.Name, res, mapping, facts.Options{Services: cfg.Services, Plan: plan})
		for _, u := range classified.Unmapped {
			out.Unmapped = append(out.Unmapped, UnmappedAttr{Env: env.Name, Address: u.Address, Path: u.Path, Source: u.Source})
		}
		facts.ApplyDerived(classified.Services, mapping)
		facts.ApplySLA(classified.Services, catalog)
		changed, err := facts.Write(opts.RepoRoot, opts.Version, classified.Services)
		if err != nil {
			return nil, err
		}
		out.Changed = append(out.Changed, changed...)
		for name, svc := range classified.Services {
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
