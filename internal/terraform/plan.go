package terraform

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"

	tfjson "github.com/hashicorp/terraform-json"
)

// Plan holds the planned values of `terraform show -json <planfile>` output,
// indexed by resource address (design D3).
type Plan struct {
	resources map[string]planResource
}

type planResource struct {
	values    map[string]any
	sensitive any
}

// LoadPlan reads a plan in JSON form.
func LoadPlan(path string) (*Plan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParsePlan(data)
}

// ParsePlan parses plan JSON. Only planned_values is used: unknown values are
// omitted there, so they stay unknown in tfdoc too.
func ParsePlan(data []byte) (*Plan, error) {
	var p tfjson.Plan
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parse plan JSON: %w", err)
	}
	out := &Plan{resources: map[string]planResource{}}
	if p.PlannedValues != nil {
		out.addModule(p.PlannedValues.RootModule)
	}
	return out, nil
}

func (p *Plan) addModule(m *tfjson.StateModule) {
	if m == nil {
		return
	}
	for _, r := range m.Resources {
		if r.Mode != tfjson.ManagedResourceMode {
			continue
		}
		var sens any
		if len(r.SensitiveValues) > 0 {
			_ = json.Unmarshal(r.SensitiveValues, &sens)
		}
		p.resources[r.Address] = planResource{values: r.AttributeValues, sensitive: sens}
	}
	for _, c := range m.ChildModules {
		p.addModule(c)
	}
}

// Lookup returns the planned value at an indexed attribute path such as
// rule[0].apply_server_side_encryption_by_default[0].kms_master_key_id, and
// whether the plan marks it (or an enclosing block) sensitive.
func (p *Plan) Lookup(address, indexedPath string) (value any, found, sensitive bool) {
	r, ok := p.resources[address]
	if !ok {
		return nil, false, false
	}
	steps := pathSteps(indexedPath)
	return walk(r.values, steps), has(r.values, steps), marked(r.sensitive, steps)
}

var stepRe = regexp.MustCompile(`([^.\[\]]+)|\[(\d+)\]`)

func pathSteps(indexedPath string) []any {
	var out []any
	for _, m := range stepRe.FindAllStringSubmatch(indexedPath, -1) {
		if m[1] != "" {
			out = append(out, m[1])
		} else {
			i, _ := strconv.Atoi(m[2])
			out = append(out, i)
		}
	}
	return out
}

func planStep(v any, s any) (any, bool) {
	switch k := s.(type) {
	case string:
		m, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		x, ok := m[k]
		return x, ok
	case int:
		l, ok := v.([]any)
		if !ok || k < 0 || k >= len(l) {
			return nil, false
		}
		return l[k], true
	}
	return nil, false
}

func walk(v any, steps []any) any {
	for _, s := range steps {
		var ok bool
		if v, ok = planStep(v, s); !ok {
			return nil
		}
	}
	return v
}

func has(v any, steps []any) bool {
	for _, s := range steps {
		var ok bool
		if v, ok = planStep(v, s); !ok {
			return false
		}
	}
	return v != nil
}

// marked reports whether sensitive_values marks the path or any prefix true.
func marked(v any, steps []any) bool {
	for _, s := range steps {
		if b, ok := v.(bool); ok {
			return b
		}
		var ok bool
		if v, ok = planStep(v, s); !ok {
			return false
		}
	}
	b, ok := v.(bool)
	return ok && b
}

// SensitiveAt reports whether a sensitive-values structure from plan JSON
// (before_sensitive, after_sensitive, sensitive_values) marks the indexed
// attribute path, or an enclosing block, as sensitive.
func SensitiveAt(sensitive any, indexedPath string) bool {
	return marked(sensitive, pathSteps(indexedPath))
}
