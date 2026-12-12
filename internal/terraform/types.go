// Package terraform statically evaluates Terraform configuration (design D2).
// It never contacts AWS or Terraform state: values that depend on resources,
// data sources, or unsupported functions are reported as unknown.
package terraform

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/zclconf/go-cty/cty"
)

// Env describes one environment to evaluate. Paths are relative to RepoRoot.
type Env struct {
	RepoRoot string
	Root     string
	Tfvars   []string
}

// Result is the evaluated configuration of one environment.
type Result struct {
	Instances []Instance
	Warnings  []string
	Files     []string // every .tf file parsed, repository-relative
}

// Instance is one resource instance after count/for_each expansion.
type Instance struct {
	Address  string // full address, e.g. module.bucket["data"].aws_s3_bucket.this
	Module   string // module path prefix, "" for the root module
	Type     string
	Name     string
	Provider string // provider source, e.g. hashicorp/aws
	Range    hcl.Range
	Attrs    []Attribute
}

// Attribute is one evaluated attribute of a resource instance.
type Attribute struct {
	Path        string    // attribute path with nested blocks joined by dots
	IndexedPath string    // like Path, with [i] after every nested block
	Value       cty.Value // meaningful only when Known
	Known       bool
	Source      hcl.Range // where the effective value is defined
	Range       hcl.Range // the attribute in the resource block
	Note        string    // comment on the attribute's line or directly above it
}

// SourceRef formats a range as <path>#L<line>.
func SourceRef(r hcl.Range) string {
	return fmt.Sprintf("%s#L%d", r.Filename, r.Start.Line)
}
