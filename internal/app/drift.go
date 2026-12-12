package app

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/lvcas0x1/tfdoc/internal/drift"
)

// DriftOptions select the plan to convert.
type DriftOptions struct {
	RepoRoot string
	Env      string
	PlanJSON string // output of terraform show -json for a refresh-only plan
	Now      time.Time
}

// DriftResult reports the written drift file and its entries.
type DriftResult struct {
	File    string        `json:"file"`
	Changed bool          `json:"changed"`
	Report  *drift.Report `json:"report"`
}

// DriftPath is the repository-relative path of an environment's drift report.
func DriftPath(env string) string { return path.Join("docs", "status", env, "drift.md") }

// Drift converts a refresh-only plan to docs/status/<env>/drift.md.
func Drift(opts DriftOptions) (*DriftResult, error) {
	p, err := LoadProject(opts.RepoRoot, false)
	if err != nil {
		return nil, err
	}
	found := false
	for _, e := range p.Config.Environments {
		found = found || e.Name == opts.Env
	}
	if !found {
		return nil, fmt.Errorf("environment %q is not in %s", opts.Env, ConfigPath)
	}
	planPath := opts.PlanJSON
	if !filepath.IsAbs(planPath) {
		planPath = p.path(planPath)
	}
	data, err := os.ReadFile(planPath)
	if err != nil {
		return nil, err
	}
	if opts.Now.IsZero() {
		opts.Now = time.Now()
	}
	rep, err := drift.Parse(data, opts.Env, p.Mapping, opts.Now)
	if err != nil {
		return nil, err
	}
	md := rep.Markdown(func(service string) string {
		return path.Join("..", "..", "services", opts.Env, service+".md")
	})
	rel := DriftPath(opts.Env)
	abs := p.path(rel)
	out := &DriftResult{File: rel, Report: rep}
	if old, err := os.ReadFile(abs); err == nil && string(old) == md {
		return out, nil
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, err
	}
	out.Changed = true
	return out, os.WriteFile(abs, []byte(md), 0o644)
}
