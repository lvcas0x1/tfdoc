// Package facts turns evaluated Terraform resources into facts classified by
// service and chapter according to the mapping (design D4).
package facts

import (
	"encoding/json"
	"math/big"
	"regexp"
	"sort"
	"strings"

	"github.com/zclconf/go-cty/cty"
	ctyjson "github.com/zclconf/go-cty/cty/json"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/terraform"
)

// Service holds the facts of one service in one environment.
type Service struct {
	Env      string
	Service  string
	Chapters map[string]map[string]config.Fact
}

// Unmapped is an attribute of an in-scope resource type that the mapping
// neither classifies nor ignores.
type Unmapped struct {
	Address string
	Path    string
	Source  string
}

// Result is the classification of one environment.
type Result struct {
	Services map[string]*Service
	Unmapped []Unmapped
}

type candidate struct {
	service, chapter, fact string
	inst                   *terraform.Instance
	attr                   terraform.Attribute
}

// Options control classification.
type Options struct {
	// Services keeps only these services when non-empty.
	Services []string
	// Plan, when set, fills facts that static evaluation left unknown and
	// marks sensitive values. Planned values never override static ones.
	Plan *terraform.Plan
}

// Classify applies the mapping to the evaluated instances of env.
func Classify(env string, res *terraform.Result, m *config.Mapping, opts Options) *Result {
	inScope := map[string]bool{}
	for _, s := range opts.Services {
		inScope[s] = true
	}
	byType := map[string]*config.ResourceMapping{}
	for i := range m.Resources {
		r := &m.Resources[i]
		if len(inScope) > 0 && !inScope[r.Service] {
			continue
		}
		byType[r.Provider+"/"+r.Type] = r
	}
	out := &Result{Services: map[string]*Service{}}
	groups := map[string][]candidate{}
	var order []string
	for i := range res.Instances {
		inst := &res.Instances[i]
		rm, ok := byType[inst.Provider+"/"+inst.Type]
		if !ok {
			continue
		}
		out.service(env, rm.Service)
		present := map[string]bool{}
		for _, a := range inst.Attrs {
			present[a.Path] = true
		}
		// A mapped top-level attribute that the configuration leaves unset
		// takes the provider's default, which tfdoc cannot know statically:
		// record it as unknown (plan JSON can fill it). Attributes inside
		// absent nested blocks describe features that are not configured,
		// so they produce no fact.
		for _, am := range rm.Attributes {
			if strings.Contains(am.Path, ".") || present[am.Path] {
				continue
			}
			key := rm.Service + "\x00" + am.Chapter + "\x00" + am.Fact
			if _, seen := groups[key]; !seen {
				order = append(order, key)
			}
			groups[key] = append(groups[key], candidate{service: rm.Service, chapter: am.Chapter, fact: am.Fact, inst: inst,
				attr: terraform.Attribute{Path: am.Path, IndexedPath: am.Path, Source: inst.Range, Range: inst.Range}})
		}
		for _, a := range inst.Attrs {
			am := findAttr(rm, a.Path)
			if am == nil {
				if !ignored(rm, a.Path) {
					out.Unmapped = append(out.Unmapped, Unmapped{Address: inst.Address, Path: a.IndexedPath, Source: terraform.SourceRef(a.Range)})
				}
				continue
			}
			if a.Known && a.Value.IsNull() {
				continue // explicitly null: not configured
			}
			key := rm.Service + "\x00" + am.Chapter + "\x00" + am.Fact
			if _, seen := groups[key]; !seen {
				order = append(order, key)
			}
			groups[key] = append(groups[key], candidate{service: rm.Service, chapter: am.Chapter, fact: am.Fact, inst: inst, attr: a})
		}
	}
	for _, key := range order {
		cands := groups[key]
		names := factNames(cands)
		for i, c := range cands {
			svc := out.service(env, c.service)
			if svc.Chapters[c.chapter] == nil {
				svc.Chapters[c.chapter] = map[string]config.Fact{}
			}
			svc.Chapters[c.chapter][names[i]] = toFact(c, opts.Plan)
		}
	}
	sort.Slice(out.Unmapped, func(i, j int) bool {
		if out.Unmapped[i].Address != out.Unmapped[j].Address {
			return out.Unmapped[i].Address < out.Unmapped[j].Address
		}
		return out.Unmapped[i].Path < out.Unmapped[j].Path
	})
	return out
}

func (r *Result) service(env, name string) *Service {
	s, ok := r.Services[name]
	if !ok {
		s = &Service{Env: env, Service: name, Chapters: map[string]map[string]config.Fact{}}
		r.Services[name] = s
	}
	return s
}

func findAttr(rm *config.ResourceMapping, path string) *config.AttributeMapping {
	for i := range rm.Attributes {
		if rm.Attributes[i].Path == path {
			return &rm.Attributes[i]
		}
	}
	return nil
}

func ignored(rm *config.ResourceMapping, path string) bool {
	for _, ig := range rm.Ignore {
		if path == ig || strings.HasPrefix(path, ig+".") {
			return true
		}
	}
	return false
}

func toFact(c candidate, plan *terraform.Plan) config.Fact {
	f := config.Fact{
		Origin:  "static",
		Address: c.inst.Address,
		Source:  terraform.SourceRef(c.attr.Source),
		Note:    c.attr.Note,
	}
	if c.attr.Known {
		f.Value = GoValue(c.attr.Value)
	} else {
		f.Status = "unknown"
	}
	if plan == nil {
		return f
	}
	v, found, sensitive := plan.Lookup(c.inst.Address, c.attr.IndexedPath)
	switch {
	case sensitive:
		f.Value, f.Status, f.Sensitive = nil, "", true
	case f.Status == "unknown" && found:
		f.Value, f.Status, f.Origin = normalizeNumbers(v), "", "plan"
	}
	return f
}

// factNames returns a unique fact name per candidate: the mapped name alone
// when there is one candidate, otherwise name__<discriminator> built from the
// address parts and nested-block indexes that differ between candidates.
func factNames(cands []candidate) []string {
	base := cands[0].fact
	if len(cands) == 1 {
		return []string{base}
	}
	tokens := make([][]string, len(cands))
	for i, c := range cands {
		tokens[i] = append(addressTokens(c.inst), blockTokens(c.attr.IndexedPath)...)
	}
	common := map[string]int{}
	for _, ts := range tokens {
		seen := map[string]bool{}
		for _, t := range ts {
			if !seen[t] {
				common[t]++
				seen[t] = true
			}
		}
	}
	names := make([]string, len(cands))
	used := map[string]int{}
	for i, ts := range tokens {
		var keep []string
		for _, t := range ts {
			if common[t] < len(cands) {
				keep = append(keep, t)
			}
		}
		suffix := sanitize(strings.Join(keep, "_"))
		if suffix == "" {
			suffix = "x"
		}
		name := base + "__" + suffix
		if n := used[name]; n > 0 {
			name = name + "_" + big.NewInt(int64(n)).String()
		}
		used[base+"__"+suffix]++
		names[i] = name
	}
	return names
}

var addrPart = regexp.MustCompile(`([A-Za-z0-9_-]+)(?:\[("?)([^\]"]*)("?)\])?`)

// addressTokens splits an address into module names, instance keys, and the
// resource name; the resource type is left out because it is shared.
func addressTokens(inst *terraform.Instance) []string {
	var out []string
	if inst.Module != "" {
		for _, m := range addrPart.FindAllStringSubmatch(inst.Module, -1) {
			if m[1] != "module" {
				out = append(out, m[1])
			}
			if m[3] != "" {
				out = append(out, m[3])
			}
		}
	}
	rest := strings.TrimPrefix(inst.Address, inst.Module)
	rest = strings.TrimPrefix(rest, ".")
	rest = strings.TrimPrefix(rest, inst.Type+".")
	for _, m := range addrPart.FindAllStringSubmatch(rest, -1) {
		out = append(out, m[1])
		if m[3] != "" {
			out = append(out, m[3])
		}
	}
	return out
}

var blockIndex = regexp.MustCompile(`([a-z0-9_]+)\[(\d+)\]`)

func blockTokens(indexedPath string) []string {
	var out []string
	for _, m := range blockIndex.FindAllStringSubmatch(indexedPath, -1) {
		out = append(out, m[1]+m[2])
	}
	return out
}

var nonID = regexp.MustCompile(`[^a-z0-9_]+`)

func sanitize(s string) string {
	s = nonID.ReplaceAllString(strings.ToLower(s), "_")
	s = strings.Trim(s, "_")
	for strings.Contains(s, "__") {
		s = strings.ReplaceAll(s, "__", "_")
	}
	return s
}

// GoValue converts a known cty value to plain Go values for YAML output.
// Integral numbers become int64.
func GoValue(v cty.Value) any {
	if v.IsNull() {
		return nil
	}
	if v.Type() == cty.Number {
		bf := v.AsBigFloat()
		if bf.IsInt() {
			if i, acc := bf.Int64(); acc == big.Exact {
				return i
			}
		}
		f, _ := bf.Float64()
		return f
	}
	if v.Type() == cty.String {
		return v.AsString()
	}
	if v.Type() == cty.Bool {
		return v.True()
	}
	js, err := ctyjson.Marshal(v, v.Type())
	if err != nil {
		return nil
	}
	var out any
	if err := json.Unmarshal(js, &out); err != nil {
		return nil
	}
	return normalizeNumbers(out)
}

func normalizeNumbers(v any) any {
	switch x := v.(type) {
	case float64:
		if x == float64(int64(x)) {
			return int64(x)
		}
		return x
	case []any:
		for i := range x {
			x[i] = normalizeNumbers(x[i])
		}
	case map[string]any:
		for k := range x {
			x[k] = normalizeNumbers(x[k])
		}
	}
	return v
}
