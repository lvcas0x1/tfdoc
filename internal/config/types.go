// Package config defines the tfdoc file formats (design D4). The Go structs
// are the single definition: JSON Schemas are inferred from them, used to
// validate YAML input, and published under schemas/ for editors.
package config

// Config is .tfdoc/config.yaml.
type Config struct {
	TfdocVersion   string        `json:"tfdoc_version,omitempty" jsonschema:"tfdoc version that last wrote this file"`
	Environments   []Environment `json:"environments" jsonschema:"environments, each documented separately under docs/services/<env>/"`
	Services       []string      `json:"services,omitempty" jsonschema:"services in scope; all mapped services when omitted"`
	BareValueAllow []string      `json:"bare_value_allow,omitempty" jsonschema:"regular expressions for text exempt from the bare-value check"`
	Publish        *Publish      `json:"publish,omitempty" jsonschema:"where the viewer is published after merge"`
}

// Environment is one Terraform environment.
type Environment struct {
	Name     string   `json:"name" jsonschema:"environment name used in document paths"`
	Root     string   `json:"root" jsonschema:"Terraform root module directory, relative to the repository root"`
	Tfvars   []string `json:"tfvars,omitempty" jsonschema:"tfvars files applied in order, relative to the repository root"`
	PlanJSON string   `json:"plan_json,omitempty" jsonschema:"optional plan JSON used to fill unknown facts"`
}

// Publish is the publication target of the viewer.
type Publish struct {
	Target string `json:"target" jsonschema:"github_pages or s3"`
	Bucket string `json:"bucket,omitempty" jsonschema:"S3 bucket name when target is s3"`
	Prefix string `json:"prefix,omitempty" jsonschema:"S3 key prefix when target is s3"`
}

// Sections is .tfdoc/schema/sections.yaml.
type Sections struct {
	Chapters []Chapter `json:"chapters" jsonschema:"chapters in document order"`
}

// Chapter is one fixed chapter of every design document.
type Chapter struct {
	ID            string   `json:"id" jsonschema:"chapter ID used in fact IDs (tf:<chapter>.<fact>)"`
	Title         string   `json:"title" jsonschema:"heading text"`
	Derivable     bool     `json:"derivable" jsonschema:"false when content cannot come from Terraform or the SLA catalog; such chapters start as draft"`
	RequiredFacts []string `json:"required_facts,omitempty" jsonschema:"fact names that the chapter must link when they exist"`
}

// Mapping is .tfdoc/mapping.yaml.
type Mapping struct {
	Resources     []ResourceMapping `json:"resources" jsonschema:"classification of resource attributes"`
	Derived       []DerivedFact     `json:"derived,omitempty" jsonschema:"facts computed from other facts of the same service"`
	NotApplicable []NotApplicable   `json:"not_applicable,omitempty" jsonschema:"chapters that do not apply to a service"`
	RequiredFacts []ServiceRequired `json:"required_facts,omitempty" jsonschema:"facts a service's chapter must link, in addition to sections.yaml"`
}

// ServiceRequired lists facts that one service's chapter must link.
type ServiceRequired struct {
	Service string   `json:"service" jsonschema:"service ID"`
	Chapter string   `json:"chapter" jsonschema:"chapter ID"`
	Facts   []string `json:"facts" jsonschema:"fact names; a name also matches <name>__<suffix>"`
}

// ResourceMapping classifies the attributes of one resource type.
type ResourceMapping struct {
	Provider   string             `json:"provider" jsonschema:"provider source, for example hashicorp/aws"`
	Type       string             `json:"type" jsonschema:"resource type, for example aws_s3_bucket"`
	Service    string             `json:"service" jsonschema:"service the resource belongs to"`
	Attributes []AttributeMapping `json:"attributes,omitempty" jsonschema:"mapped attributes"`
	Ignore     []string           `json:"ignore,omitempty" jsonschema:"attribute paths deliberately not documented"`
}

// AttributeMapping maps one attribute path to a chapter and fact name.
type AttributeMapping struct {
	Path    string            `json:"path" jsonschema:"attribute path; nested blocks are joined with dots"`
	Chapter string            `json:"chapter" jsonschema:"chapter ID"`
	Fact    string            `json:"fact" jsonschema:"fact name within the chapter"`
	Unit    string            `json:"unit,omitempty" jsonschema:"unit shown after numeric values"`
	Labels  map[string]string `json:"labels,omitempty" jsonschema:"display text per value for boolean and enumerated facts"`
}

// DerivedFact is a fact computed from another fact across a service's resources.
type DerivedFact struct {
	Service string `json:"service" jsonschema:"service ID"`
	Chapter string `json:"chapter" jsonschema:"chapter ID of the derived fact"`
	Fact    string `json:"fact" jsonschema:"name of the derived fact"`
	Op      string `json:"op" jsonschema:"distinct_count, count, all, or any"`
	Of      string `json:"of" jsonschema:"fact ID (<chapter>.<fact>) the operation runs over"`
	Value   any    `json:"value,omitempty" jsonschema:"value compared by all and any"`
}

// NotApplicable marks a chapter as not applicable to a service.
type NotApplicable struct {
	Service string `json:"service" jsonschema:"service ID"`
	Chapter string `json:"chapter" jsonschema:"chapter ID"`
	Reason  string `json:"reason" jsonschema:"reason stated in the chapter body"`
}

// SLACatalog is .tfdoc/sla.yaml.
type SLACatalog struct {
	Services []ServiceSLA `json:"services" jsonschema:"SLA entries per service"`
}

// ServiceSLA holds the published commitments of one service.
type ServiceSLA struct {
	Service     string       `json:"service" jsonschema:"service ID"`
	Published   *bool        `json:"published,omitempty" jsonschema:"false when the service has no published SLA; defaults to true"`
	SourceURL   string       `json:"source_url,omitempty" jsonschema:"page that shows the service has no SLA (the AWS SLA index) when published is false"`
	Select      string       `json:"select,omitempty" jsonschema:"first (default) or all matching commitments"`
	Commitments []Commitment `json:"commitments,omitempty" jsonschema:"commitments in evaluation order"`
}

// Commitment is one published SLA commitment and when it applies.
type Commitment struct {
	Name               string      `json:"name" jsonschema:"commitment name as published"`
	UptimePercent      float64     `json:"uptime_percent" jsonschema:"committed monthly uptime percentage"`
	When               []Condition `json:"when,omitempty" jsonschema:"conditions over facts; all must hold"`
	Publisher          string      `json:"publisher" jsonschema:"publisher of the SLA, for example AWS or Red Hat"`
	SourceURL          string      `json:"source_url" jsonschema:"SLA page URL"`
	CheckedLastUpdated string      `json:"checked_last_updated" jsonschema:"Last Updated date of the SLA page when a human last reviewed it (YYYY-MM-DD)"`
}

// Condition compares a fact with a value.
type Condition struct {
	Fact  string `json:"fact" jsonschema:"fact ID (<chapter>.<fact>)"`
	Op    string `json:"op" jsonschema:"eq, ne, gt, gte, lt, lte, in, or exists"`
	Value any    `json:"value,omitempty" jsonschema:"value to compare; a list for in"`
}

// FactsFile is docs/services/<env>/<service>.facts.yaml. It is generated by
// tfdoc scan and never edited by hand.
type FactsFile struct {
	TfdocVersion string                     `json:"tfdoc_version,omitempty" jsonschema:"tfdoc version that wrote this file"`
	Env          string                     `json:"env" jsonschema:"environment name"`
	Service      string                     `json:"service" jsonschema:"service ID"`
	Chapters     map[string]map[string]Fact `json:"chapters" jsonschema:"facts per chapter ID and fact name"`
}

// Fact is one machine-extracted value.
type Fact struct {
	Value     any    `json:"value,omitempty" jsonschema:"resolved value; absent when status is unknown or the value is sensitive"`
	Status    string `json:"status,omitempty" jsonschema:"unknown when the value could not be resolved"`
	Sensitive bool   `json:"sensitive,omitempty" jsonschema:"true when the value is sensitive and not stored"`
	Origin    string `json:"origin" jsonschema:"static, plan, derived, or sla_catalog"`
	Address   string `json:"address,omitempty" jsonschema:"resource address"`
	Source    string `json:"source" jsonschema:"where the effective value is defined: <path>#L<n>, or the SLA page URL"`
	Note      string `json:"note,omitempty" jsonschema:"Terraform comment attached to the attribute; never treated as the value"`
}

// FrontMatter is the YAML front matter of a design document.
type FrontMatter struct {
	TfdocVersion string            `json:"tfdoc_version,omitempty" jsonschema:"tfdoc version that last wrote this document"`
	Env          string            `json:"env" jsonschema:"environment name"`
	Service      string            `json:"service" jsonschema:"service ID"`
	Chapters     map[string]string `json:"chapters" jsonschema:"status per chapter ID: accepted, proposed, or draft"`
	Declared     map[string]any    `json:"declared,omitempty" jsonschema:"human-declared design targets such as rpo_minutes"`
}
