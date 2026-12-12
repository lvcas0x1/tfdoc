package facts

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

// matching returns the facts of a chapter named name or name__<suffix>,
// sorted by fact name.
func matching(chapters map[string]map[string]config.Fact, factID string) []config.Fact {
	ch, name, ok := strings.Cut(factID, ".")
	if !ok {
		return nil
	}
	var names []string
	for n := range chapters[ch] {
		if n == name || strings.HasPrefix(n, name+"__") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	out := make([]config.Fact, len(names))
	for i, n := range names {
		out[i] = chapters[ch][n]
	}
	return out
}

// ApplyDerived adds the derived facts of the mapping to each service.
func ApplyDerived(services map[string]*Service, m *config.Mapping) {
	for _, d := range m.Derived {
		svc, ok := services[d.Service]
		if !ok {
			continue
		}
		inputs := matching(svc.Chapters, d.Of)
		f := config.Fact{Origin: "derived", Source: derivedSource(inputs)}
		unknown := false
		for _, in := range inputs {
			if in.Status == "unknown" || in.Sensitive {
				unknown = true
			}
		}
		switch d.Op {
		case "count":
			f.Value = int64(len(inputs))
		case "distinct_count":
			if unknown {
				f.Status = "unknown"
				break
			}
			seen := map[string]bool{}
			for _, in := range inputs {
				seen[fmt.Sprintf("%v", in.Value)] = true
			}
			f.Value = int64(len(seen))
		case "all", "any":
			if unknown {
				f.Status = "unknown"
				break
			}
			all, anyMatch := true, false
			for _, in := range inputs {
				if equalValues(in.Value, d.Value) {
					anyMatch = true
				} else {
					all = false
				}
			}
			if d.Op == "all" {
				f.Value = all
			} else {
				f.Value = anyMatch
			}
		}
		if svc.Chapters[d.Chapter] == nil {
			svc.Chapters[d.Chapter] = map[string]config.Fact{}
		}
		svc.Chapters[d.Chapter][d.Fact] = f
	}
}

func derivedSource(inputs []config.Fact) string {
	if len(inputs) == 0 {
		return ""
	}
	return inputs[0].Source
}

// equalValues compares fact values loosely: numbers by value, others deeply.
func equalValues(a, b any) bool {
	if fa, ok := toFloat(a); ok {
		if fb, ok := toFloat(b); ok {
			return fa == fb
		}
	}
	return reflect.DeepEqual(a, b)
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}
