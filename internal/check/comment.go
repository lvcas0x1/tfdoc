package check

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

// Comments warns when a fact's note (its Terraform comment) contains a
// number that differs from the fact's numeric value. Comments go stale more
// easily than code, and a human decides whether to fix the comment or the
// value.
func Comments(env, service, file string, facts map[string]map[string]config.Fact) []Finding {
	var out []Finding
	chapters := make([]string, 0, len(facts))
	for ch := range facts {
		chapters = append(chapters, ch)
	}
	sort.Strings(chapters)
	for _, ch := range chapters {
		names := make([]string, 0, len(facts[ch]))
		for n := range facts[ch] {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, name := range names {
			f := facts[ch][name]
			want, ok := numeric(f.Value)
			if f.Note == "" || !ok {
				continue
			}
			for _, n := range standaloneNumbers(Normalize(f.Note)) {
				got, err := strconv.ParseFloat(n, 64)
				if err == nil && got != want {
					out = append(out, Finding{
						Severity: Warning, Assignee: Human, Check: CheckComment,
						Env: env, Service: service, Chapter: ch, File: file,
						Message: fmt.Sprintf("the Terraform comment %q on %s says %s, but fact %s.%s is %v", f.Note, f.Address, n, ch, name, f.Value),
					})
					break
				}
			}
		}
	}
	return out
}

func numeric(v any) (float64, bool) {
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
