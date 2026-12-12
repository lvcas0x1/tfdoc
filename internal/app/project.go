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
	ConfigPath   = ".tfdoc/config.yaml"
	MappingPath  = ".tfdoc/mapping.yaml"
	SLAPath      = ".tfdoc/sla.yaml"
	SectionsPath = ".tfdoc/schema/sections.yaml"
	RulesDir     = ".tfdoc/rules"
	LockPath     = ".tfdoc/lock.json"
)

// Project is a Terraform repository configured for tfdoc.
type Project struct {
	Root     string
	Config   *config.Config
	Mapping  *config.Mapping
	SLA      *config.SLACatalog // nil when .tfdoc/sla.yaml does not exist
	Sections *config.Sections   // nil unless loaded with sections
}

// LoadProject reads the configuration files. Sections are required only
// when withSections is true.
func LoadProject(root string, withSections bool) (*Project, error) {
	p := &Project{Root: root}
	var err error
	if p.Config, err = config.LoadFile[config.Config](config.KindConfig, p.path(ConfigPath)); err != nil {
		return nil, err
	}
	if p.Mapping, err = config.LoadFile[config.Mapping](config.KindMapping, p.path(MappingPath)); err != nil {
		return nil, err
	}
	if _, statErr := os.Stat(p.path(SLAPath)); statErr == nil {
		if p.SLA, err = config.LoadFile[config.SLACatalog](config.KindSLA, p.path(SLAPath)); err != nil {
			return nil, err
		}
	}
	if withSections {
		if p.Sections, err = config.LoadFile[config.Sections](config.KindSections, p.path(SectionsPath)); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func (p *Project) path(rel string) string { return filepath.Join(p.Root, filepath.FromSlash(rel)) }

// Extraction is the in-memory result of fact extraction for one environment.
type Extraction struct {
	Env      string
	Facts    *facts.Result
	Warnings []string
}

// Extract evaluates one environment and returns its facts, including
// derived facts and SLA commitments, without writing anything. planOverride
// replaces the environment's plan_json when set.
func (p *Project) Extract(env config.Environment, planOverride string) (*Extraction, error) {
	res, err := terraform.Load(terraform.Env{RepoRoot: p.Root, Root: env.Root, Tfvars: env.Tfvars})
	if err != nil {
		return nil, fmt.Errorf("environment %s: %w", env.Name, err)
	}
	out := &Extraction{Env: env.Name}
	for _, w := range res.Warnings {
		out.Warnings = append(out.Warnings, env.Name+": "+w)
	}
	planPath := env.PlanJSON
	if planOverride != "" {
		planPath = planOverride
	}
	var plan *terraform.Plan
	if planPath != "" {
		if !filepath.IsAbs(planPath) {
			planPath = p.path(planPath)
		}
		if plan, err = terraform.LoadPlan(planPath); err != nil {
			return nil, fmt.Errorf("environment %s: %w", env.Name, err)
		}
	}
	out.Facts = facts.Classify(env.Name, res, p.Mapping, facts.Options{Services: p.Config.Services, Plan: plan})
	facts.ApplyDerived(out.Facts.Services, p.Mapping)
	facts.ApplySLA(out.Facts.Services, p.SLA)
	return out, nil
}
