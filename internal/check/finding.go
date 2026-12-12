// Package check implements the tfdoc check guardrails (document-validation
// spec). Every finding names who must act: the agent or a human.
package check

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

// Severity of a finding.
type Severity string

// Severities.
const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

// Assignee is who must act on a finding.
type Assignee string

// Assignees.
const (
	Agent Assignee = "agent"
	Human Assignee = "human"
)

// Finding is one guardrail result.
type Finding struct {
	Severity Severity `json:"severity"`
	Assignee Assignee `json:"assignee"`
	Check    string   `json:"check"`
	Env      string   `json:"env,omitempty"`
	Service  string   `json:"service,omitempty"`
	Chapter  string   `json:"chapter,omitempty"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Message  string   `json:"message"`
}

// Check names.
const (
	CheckConfig        = "config"
	CheckFactsFile     = "facts-file"
	CheckUnmapped      = "unmapped"
	CheckDocument      = "document"
	CheckOrphan        = "orphaned-document"
	CheckFrontMatter   = "front-matter"
	CheckStructure     = "structure"
	CheckRequired      = "required-facts"
	CheckFactLink      = "fact-link"
	CheckUnknownFact   = "unknown-fact"
	CheckBareValue     = "bare-value"
	CheckADR           = "adr"
	CheckPending       = "pending-approval"
	CheckPrinciple     = "principle"
	CheckComment       = "contradicting-comment"
	CheckStale         = "stale"
	CheckNotApplicable = "not-applicable"
	CheckImport        = "import"
)

// Report is the result of tfdoc check.
type Report struct {
	Findings []Finding `json:"findings"`
	Errors   int       `json:"errors"`
	Warnings int       `json:"warnings"`
}

// Add appends findings.
func (r *Report) Add(fs ...Finding) { r.Findings = append(r.Findings, fs...) }

// Finish sorts findings and counts them.
func (r *Report) Finish() {
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	sort.SliceStable(r.Findings, func(i, j int) bool {
		a, b := r.Findings[i], r.Findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Check < b.Check
	})
	r.Errors, r.Warnings = 0, 0
	for _, f := range r.Findings {
		if f.Severity == Error {
			r.Errors++
		} else {
			r.Warnings++
		}
	}
}

// HasErrors reports whether any error-level finding exists.
func (r *Report) HasErrors() bool { return r.Errors > 0 }

// AgentErrors returns the error-level findings assigned to the agent.
func (r *Report) AgentErrors() []Finding {
	var out []Finding
	for _, f := range r.Findings {
		if f.Severity == Error && f.Assignee == Agent {
			out = append(out, f)
		}
	}
	return out
}

// WriteJSON writes the report as JSON.
func (r *Report) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// WriteText writes one line per finding and a summary.
func (r *Report) WriteText(w io.Writer) {
	for _, f := range r.Findings {
		loc := f.File
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		if loc == "" {
			loc = "-"
		}
		scope := f.Env
		if f.Service != "" {
			scope += "/" + f.Service
		}
		if f.Chapter != "" {
			scope += "/" + f.Chapter
		}
		if scope != "" {
			scope = " [" + scope + "]"
		}
		fmt.Fprintf(w, "%s %s (%s, %s)%s: %s\n", loc, f.Severity, f.Check, f.Assignee, scope, f.Message)
	}
	fmt.Fprintf(w, "%d error(s), %d warning(s)\n", r.Errors, r.Warnings)
}
