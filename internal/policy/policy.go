// Package policy evaluates the design principles written as Rego rules in
// .tfdoc/rules with embedded OPA (design D8).
//
// Rules use package tfdoc.rules and add messages to the deny set:
//
//	package tfdoc.rules
//
//	deny contains msg if {
//	    input.env == "prod"
//	    ...
//	    msg := "..."
//	}
package policy

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/open-policy-agent/opa/v1/rego"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

// Query is the rule entry point.
const Query = "data.tfdoc.rules.deny"

// Engine holds compiled rules.
type Engine struct {
	query *rego.PreparedEvalQuery
}

// Load compiles every .rego file in dir. It returns nil without error when
// the directory has no rules.
func Load(ctx context.Context, dir string) (*Engine, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	opts := []func(*rego.Rego){rego.Query(Query)}
	n := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".rego") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		src, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		opts = append(opts, rego.Module(p, string(src)))
		n++
	}
	if n == 0 {
		return nil, nil
	}
	q, err := rego.New(opts...).PrepareForEval(ctx)
	if err != nil {
		return nil, fmt.Errorf("compile rules in %s: %w", dir, err)
	}
	return &Engine{query: &q}, nil
}

// FactInput is one fact as rules see it.
type FactInput struct {
	Value any  `json:"value"`
	Known bool `json:"known"`
}

// Input is the document-level input of the rules.
type Input struct {
	Env      string                          `json:"env"`
	Service  string                          `json:"service"`
	Facts    map[string]map[string]FactInput `json:"facts"`
	Declared map[string]any                  `json:"declared"`
	Chapters map[string]string               `json:"chapters"`
}

// NewInput builds the rule input of one document.
func NewInput(env, service string, facts map[string]map[string]config.Fact, fm *config.FrontMatter) Input {
	in := Input{Env: env, Service: service, Facts: map[string]map[string]FactInput{}, Declared: map[string]any{}, Chapters: map[string]string{}}
	for ch, fs := range facts {
		in.Facts[ch] = map[string]FactInput{}
		for name, f := range fs {
			known := f.Status != "unknown" && !f.Sensitive
			fi := FactInput{Known: known}
			if known {
				fi.Value = f.Value
			}
			in.Facts[ch][name] = fi
		}
	}
	if fm != nil {
		for k, v := range fm.Declared {
			in.Declared[k] = v
		}
		for k, v := range fm.Chapters {
			in.Chapters[k] = v
		}
	}
	return in
}

// Evaluate returns the sorted deny messages for one document.
func (e *Engine) Evaluate(ctx context.Context, in Input) ([]string, error) {
	if e == nil {
		return nil, nil
	}
	rs, err := e.query.Eval(ctx, rego.EvalInput(in))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range rs {
		for _, expr := range r.Expressions {
			set, ok := expr.Value.([]any)
			if !ok {
				continue
			}
			for _, m := range set {
				out = append(out, fmt.Sprint(m))
			}
		}
	}
	sort.Strings(out)
	return out, nil
}
