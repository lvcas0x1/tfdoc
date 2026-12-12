package importer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/lvcas0x1/tfdoc/internal/check"
	"github.com/lvcas0x1/tfdoc/internal/config"
)

// Dispositions of a statement.
const (
	DispChapter  = "chapter"  // content of a chapter
	DispDeclared = "declared" // a design target for front matter declared
	DispADR      = "adr"      // a past decision recorded as an ADR
	DispDiscard  = "discard"  // not carried over (reason required)
)

// Resolutions of a mismatch, decided by a human.
const (
	ResolutionDocWrong       = "doc_wrong"       // the legacy document was wrong; Terraform stands
	ResolutionTerraformWrong = "terraform_wrong" // Terraform is wrong; an ADR or a Terraform change follows
)

// Claim is the agent's classification of one statement.
type Claim struct {
	ID          string `yaml:"id"`
	Disposition string `yaml:"disposition"`
	Env         string `yaml:"env,omitempty"`
	Service     string `yaml:"service,omitempty"`
	Chapter     string `yaml:"chapter,omitempty"`
	Fact        string `yaml:"fact,omitempty"`    // <chapter>.<fact> the statement states a value of
	Claimed     any    `yaml:"claimed,omitempty"` // the value as the statement states it, e.g. "7 日"
	Declared    string `yaml:"declared,omitempty"`
	Reason      string `yaml:"reason,omitempty"`
	Resolution  string `yaml:"resolution,omitempty"`
}

// Claims is .tfdoc/import/claims.yaml.
type Claims struct {
	Claims []Claim `yaml:"claims"`
}

// ReadClaims loads the claims file.
func ReadClaims(root string) (*Claims, error) {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(ClaimsPath)))
	if err != nil {
		return nil, err
	}
	var c Claims
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", ClaimsPath, err)
	}
	return &c, nil
}

// Verification statuses.
const (
	Match    = "match"
	Mismatch = "mismatch"
	NoFact   = "no-fact"
	Unknown  = "unknown"
)

// Item is one verified claim.
type Item struct {
	ID         string `json:"id"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Text       string `json:"text"`
	Env        string `json:"env,omitempty"`
	Service    string `json:"service,omitempty"`
	Fact       string `json:"fact,omitempty"`
	Claimed    any    `json:"claimed"`
	Actual     any    `json:"actual,omitempty"`
	Status     string `json:"status"`
	Resolution string `json:"resolution,omitempty"`
}

// Result is the outcome of tfdoc import verify.
type Result struct {
	Unclassified []string `json:"unclassified"`
	Invalid      []string `json:"invalid"`
	Items        []Item   `json:"items"`
}

// Failed reports whether verification failed: statements are unclassified
// or claims are invalid. Mismatches do not fail verify; check reports
// unresolved ones to a human.
func (r *Result) Failed() bool { return len(r.Unclassified) > 0 || len(r.Invalid) > 0 }

// UnresolvedMismatches returns mismatches without a human resolution.
func (r *Result) UnresolvedMismatches() []Item {
	var out []Item
	for _, it := range r.Items {
		if it.Status == Mismatch && it.Resolution == "" {
			out = append(out, it)
		}
	}
	return out
}

// FactsFunc returns the facts of an environment and service, or nil.
type FactsFunc func(env, service string) map[string]map[string]config.Fact

// LabelsFunc returns the labels of a fact of a service.
type LabelsFunc func(service, chapter, fact string) map[string]string

// Verify checks that every statement is classified and compares every
// claimed value with the facts.
func Verify(b *Bundle, c *Claims, facts FactsFunc, labels LabelsFunc) *Result {
	res := &Result{Unclassified: []string{}, Invalid: []string{}, Items: []Item{}}
	byID := map[string]Claim{}
	for _, cl := range c.Claims {
		if _, dup := byID[cl.ID]; dup {
			res.Invalid = append(res.Invalid, cl.ID+": classified more than once")
		}
		byID[cl.ID] = cl
		if err := validate(cl); err != nil {
			res.Invalid = append(res.Invalid, cl.ID+": "+err.Error())
		}
	}
	known := map[string]bool{}
	for _, s := range b.Statements {
		known[s.ID] = true
		cl, ok := byID[s.ID]
		if !ok {
			res.Unclassified = append(res.Unclassified, s.ID)
			continue
		}
		if cl.Claimed == nil {
			continue
		}
		it := Item{ID: s.ID, File: s.File, Line: s.Line, Text: s.Text, Env: cl.Env, Service: cl.Service, Fact: cl.Fact, Claimed: cl.Claimed, Resolution: cl.Resolution}
		it.Status, it.Actual = compare(cl, facts, labels)
		res.Items = append(res.Items, it)
	}
	for _, cl := range c.Claims {
		if !known[cl.ID] {
			res.Invalid = append(res.Invalid, cl.ID+": not a statement in the bundle")
		}
	}
	sort.Strings(res.Invalid)
	return res
}

func validate(cl Claim) error {
	switch cl.Disposition {
	case DispChapter:
		if cl.Env == "" || cl.Service == "" || cl.Chapter == "" {
			return errors.New("chapter disposition needs env, service, and chapter")
		}
	case DispDeclared:
		if cl.Declared == "" {
			return errors.New("declared disposition needs a declared key")
		}
	case DispADR:
		if cl.Service == "" || cl.Chapter == "" {
			return errors.New("adr disposition needs service and chapter")
		}
	case DispDiscard:
		if strings.TrimSpace(cl.Reason) == "" {
			return errors.New("discard needs a reason")
		}
	default:
		return fmt.Errorf("unknown disposition %q (use chapter, declared, adr, or discard)", cl.Disposition)
	}
	if cl.Fact != "" && !strings.Contains(cl.Fact, ".") {
		return fmt.Errorf("fact %q must be <chapter>.<fact>", cl.Fact)
	}
	switch cl.Resolution {
	case "", ResolutionDocWrong, ResolutionTerraformWrong:
	default:
		return fmt.Errorf("unknown resolution %q (use %s or %s)", cl.Resolution, ResolutionDocWrong, ResolutionTerraformWrong)
	}
	return nil
}

func compare(cl Claim, facts FactsFunc, labels LabelsFunc) (string, any) {
	if cl.Fact == "" || cl.Disposition == DispDeclared {
		return NoFact, nil
	}
	fs := facts(cl.Env, cl.Service)
	ch, name, _ := strings.Cut(cl.Fact, ".")
	f, ok := fs[ch][name]
	if !ok {
		return NoFact, nil
	}
	if f.Status == "unknown" || f.Sensitive {
		return Unknown, nil
	}
	base, _, _ := strings.Cut(name, "__")
	if check.Matches(fmt.Sprint(cl.Claimed), f.Value, labels(cl.Service, ch, base)) {
		return Match, f.Value
	}
	return Mismatch, f.Value
}

// Report renders .tfdoc/import/report.md.
func Report(r *Result) string {
	var b strings.Builder
	b.WriteString("# Import report\n\nGenerated by `tfdoc import verify`. Values stated in the imported documents and comments, compared with the Terraform facts.\n\n")
	counts := map[string]int{}
	for _, it := range r.Items {
		counts[it.Status]++
	}
	fmt.Fprintf(&b, "- match: %d\n- mismatch: %d (unresolved: %d)\n- no-fact: %d\n- unknown: %d\n- unclassified statements: %d\n\n",
		counts[Match], counts[Mismatch], len(r.UnresolvedMismatches()), counts[NoFact], counts[Unknown], len(r.Unclassified))
	section := func(title, status, note string) {
		var rows []Item
		for _, it := range r.Items {
			if it.Status == status {
				rows = append(rows, it)
			}
		}
		if len(rows) == 0 {
			return
		}
		fmt.Fprintf(&b, "## %s\n\n%s\n\n| Source | Statement | Fact | Claimed | Terraform | Resolution |\n|---|---|---|---|---|---|\n", title, note)
		for _, it := range rows {
			res := it.Resolution
			if res == "" && status == Mismatch {
				res = "**undecided**"
			}
			fmt.Fprintf(&b, "| `%s:%d` | %s | %s | %s | %s | %s |\n", it.File, it.Line, cell(it.Text), code(it.Env+"/"+it.Service+" "+it.Fact), cell(fmt.Sprint(it.Claimed)), cell(valueOr(it.Actual)), res)
		}
		b.WriteString("\n")
	}
	section("Mismatches", Mismatch, "The legacy text and Terraform disagree. A human records `resolution: doc_wrong` (Terraform stands) or `resolution: terraform_wrong` (follow with an ADR or a Terraform change) in claims.yaml.")
	section("Not in Terraform", NoFact, "Values Terraform does not define. Make them declared values, chapter prose, or discard them.")
	section("Unverifiable", Unknown, "The fact is unknown or sensitive in Terraform.")
	section("Matches", Match, "The legacy text agrees with Terraform.")
	if len(r.Unclassified) > 0 {
		b.WriteString("## Unclassified statements\n\n")
		for _, id := range r.Unclassified {
			fmt.Fprintf(&b, "- `%s`\n", id)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func valueOr(v any) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprint(v)
}

func code(s string) string { return "`" + strings.TrimSpace(s) + "`" }

func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }
