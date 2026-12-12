// Package drift converts the resource_drift of a refresh-only plan into a
// Markdown report (drift-reporting spec, design D13).
package drift

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"

	tfjson "github.com/hashicorp/terraform-json"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/terraform"
)

// Mask replaces every sensitive value.
const Mask = "(sensitive)"

// Entry is one drifted attribute.
type Entry struct {
	Fingerprint string `json:"fingerprint"` // env|address|attribute, stable for issue deduplication
	Address     string `json:"address"`
	Type        string `json:"type"`
	Attribute   string `json:"attribute"` // indexed path, e.g. rule[0].status
	State       any    `json:"state"`     // value in Terraform state (masked when sensitive)
	AWS         any    `json:"aws"`       // value found in AWS (masked when sensitive)
	Sensitive   bool   `json:"sensitive,omitempty"`
	Service     string `json:"service,omitempty"` // set when the attribute is mapped to a fact
	Chapter     string `json:"chapter,omitempty"`
	Fact        string `json:"fact,omitempty"` // mapped fact name, without instance suffix
}

// Report is the drift of one environment.
type Report struct {
	Env       string  `json:"env"`
	CheckedAt string  `json:"checked_at"`
	Entries   []Entry `json:"entries"`
}

// Parse reads plan JSON and returns the drift of env. CheckedAt is the
// plan's timestamp, or now when the plan has none.
func Parse(data []byte, env string, m *config.Mapping, now time.Time) (*Report, error) {
	var p tfjson.Plan
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parse plan JSON: %w", err)
	}
	rep := &Report{Env: env, CheckedAt: p.Timestamp, Entries: []Entry{}}
	if rep.CheckedAt == "" {
		rep.CheckedAt = now.UTC().Format(time.RFC3339)
	}
	for _, rc := range p.ResourceDrift {
		if rc == nil || rc.Change == nil || rc.Mode != tfjson.ManagedResourceMode {
			continue
		}
		provider := normalizeProvider(rc.ProviderName)
		var paths []string
		diff("", rc.Change.Before, rc.Change.After, &paths)
		for _, path := range paths {
			e := Entry{
				Fingerprint: env + "|" + rc.Address + "|" + path,
				Address:     rc.Address,
				Type:        rc.Type,
				Attribute:   path,
				State:       walk(rc.Change.Before, path),
				AWS:         walk(rc.Change.After, path),
			}
			if terraform.SensitiveAt(rc.Change.BeforeSensitive, path) || terraform.SensitiveAt(rc.Change.AfterSensitive, path) {
				e.State, e.AWS, e.Sensitive = Mask, Mask, true
			}
			if am, svc := lookup(m, provider, rc.Type, plainPath(path)); am != nil {
				e.Service, e.Chapter, e.Fact = svc, am.Chapter, am.Fact
			}
			rep.Entries = append(rep.Entries, e)
		}
	}
	sort.Slice(rep.Entries, func(i, j int) bool { return rep.Entries[i].Fingerprint < rep.Entries[j].Fingerprint })
	return rep, nil
}

func normalizeProvider(name string) string {
	return strings.TrimPrefix(strings.ToLower(name), "registry.terraform.io/")
}

var index = regexp.MustCompile(`\[\d+\]`)

func plainPath(p string) string { return index.ReplaceAllString(p, "") }

func lookup(m *config.Mapping, provider, typ, path string) (*config.AttributeMapping, string) {
	if m == nil {
		return nil, ""
	}
	for _, r := range m.Resources {
		if r.Provider != provider || r.Type != typ {
			continue
		}
		for i := range r.Attributes {
			if r.Attributes[i].Path == path {
				return &r.Attributes[i], r.Service
			}
		}
	}
	return nil, ""
}

// diff appends the indexed paths of leaves that differ between a and b.
// Lists of different lengths and type changes are reported at their path.
func diff(path string, a, b any, out *[]string) {
	if reflect.DeepEqual(a, b) {
		return
	}
	am, aok := a.(map[string]any)
	bm, bok := b.(map[string]any)
	if aok && bok {
		keys := map[string]bool{}
		for k := range am {
			keys[k] = true
		}
		for k := range bm {
			keys[k] = true
		}
		sorted := make([]string, 0, len(keys))
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		for _, k := range sorted {
			diff(join(path, k), am[k], bm[k], out)
		}
		return
	}
	al, aok := a.([]any)
	bl, bok := b.([]any)
	if aok && bok && len(al) == len(bl) {
		for i := range al {
			diff(fmt.Sprintf("%s[%d]", path, i), al[i], bl[i], out)
		}
		return
	}
	if path != "" {
		*out = append(*out, path)
	}
}

func join(prefix, k string) string {
	if prefix == "" {
		return k
	}
	return prefix + "." + k
}

var stepRe = regexp.MustCompile(`([^.\[\]]+)|\[(\d+)\]`)

func walk(v any, path string) any {
	for _, m := range stepRe.FindAllStringSubmatch(path, -1) {
		if m[1] != "" {
			mm, ok := v.(map[string]any)
			if !ok {
				return nil
			}
			v = mm[m[1]]
			continue
		}
		var i int
		fmt.Sscanf(m[2], "%d", &i)
		l, ok := v.([]any)
		if !ok || i >= len(l) {
			return nil
		}
		v = l[i]
	}
	return v
}

// Markdown renders the report. docLink returns the relative link from the
// report to a service document.
func (r *Report) Markdown(docLink func(service string) string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Drift: %s\n\n", r.Env)
	fmt.Fprintf(&b, "Checked at %s with `terraform plan -refresh-only`.\n\n", r.CheckedAt)
	if len(r.Entries) == 0 {
		b.WriteString("No drift found: the AWS resources match the Terraform state.\n")
		return b.String()
	}
	fmt.Fprintf(&b, "%d drifted attribute(s). State is the value Terraform recorded; AWS is the value found in AWS.\n\n", len(r.Entries))
	b.WriteString("| Resource | Attribute | State | AWS | Design document |\n|---|---|---|---|---|\n")
	for _, e := range r.Entries {
		doc := "not documented"
		if e.Service != "" {
			doc = fmt.Sprintf("[%s / %s](%s) (`%s.%s`)", e.Service, e.Chapter, docLink(e.Service), e.Chapter, e.Fact)
		}
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | %s |\n", cell(e.Address), cell(e.Attribute), value(e.State), value(e.AWS), doc)
	}
	return b.String()
}

func value(v any) string {
	if v == nil {
		return "(none)"
	}
	if s, ok := v.(string); ok && s == Mask {
		return Mask
	}
	j, err := json.Marshal(v)
	if err != nil {
		return cell(fmt.Sprint(v))
	}
	return "`" + cell(string(j)) + "`"
}

func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }
