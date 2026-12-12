package config

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
)

// Kind identifies one tfdoc file format.
type Kind string

// File formats with a published schema.
const (
	KindConfig      Kind = "config"
	KindSections    Kind = "sections"
	KindMapping     Kind = "mapping"
	KindSLA         Kind = "sla"
	KindFacts       Kind = "facts"
	KindFrontMatter Kind = "front-matter"
)

// Kinds lists every kind in a stable order.
var Kinds = []Kind{KindConfig, KindSections, KindMapping, KindSLA, KindFacts, KindFrontMatter}

const (
	draft2020    = "https://json-schema.org/draft/2020-12/schema"
	schemaIDBase = "https://raw.githubusercontent.com/lvcas0x1/tfdoc/main/schemas/"

	idPattern     = `^[a-z][a-z0-9_]*$`
	envPattern    = `^[a-z][a-z0-9-]*$`
	factIDPattern = `^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`
	datePattern   = `^[0-9]{4}-[0-9]{2}-[0-9]{2}$`
	httpsPattern  = `^https://`
)

// FileName is the published schema file name of a kind.
func (k Kind) FileName() string { return string(k) + ".schema.json" }

var kindTypes = map[Kind]reflect.Type{
	KindConfig:      reflect.TypeFor[Config](),
	KindSections:    reflect.TypeFor[Sections](),
	KindMapping:     reflect.TypeFor[Mapping](),
	KindSLA:         reflect.TypeFor[SLACatalog](),
	KindFacts:       reflect.TypeFor[FactsFile](),
	KindFrontMatter: reflect.TypeFor[FrontMatter](),
}

var kindTitles = map[Kind]string{
	KindConfig:      "tfdoc .tfdoc/config.yaml",
	KindSections:    "tfdoc .tfdoc/schema/sections.yaml",
	KindMapping:     "tfdoc .tfdoc/mapping.yaml",
	KindSLA:         "tfdoc .tfdoc/sla.yaml",
	KindFacts:       "tfdoc docs/services/<env>/<service>.facts.yaml",
	KindFrontMatter: "tfdoc design document front matter",
}

// Schema returns the JSON Schema of a kind, inferred from its Go struct and
// refined with enumerations, patterns, and bounds.
func Schema(k Kind) (*jsonschema.Schema, error) {
	t, ok := kindTypes[k]
	if !ok {
		return nil, fmt.Errorf("unknown kind %q", k)
	}
	s, err := jsonschema.ForType(t, nil)
	if err != nil {
		return nil, fmt.Errorf("infer schema for %s: %w", k, err)
	}
	s.Schema = draft2020
	s.ID = schemaIDBase + k.FileName()
	s.Title = kindTitles[k]
	disallowNull(s)
	if err := refine(k, s); err != nil {
		return nil, fmt.Errorf("refine schema for %s: %w", k, err)
	}
	return s, nil
}

var (
	resolvedMu sync.Mutex
	resolved   = map[Kind]*jsonschema.Resolved{}
)

func resolvedSchema(k Kind) (*jsonschema.Resolved, error) {
	resolvedMu.Lock()
	defer resolvedMu.Unlock()
	if r, ok := resolved[k]; ok {
		return r, nil
	}
	s, err := Schema(k)
	if err != nil {
		return nil, err
	}
	r, err := s.Resolve(nil)
	if err != nil {
		return nil, fmt.Errorf("resolve schema for %s: %w", k, err)
	}
	resolved[k] = r
	return r, nil
}

// disallowNull removes "null" from the types inferred for slices and maps
// (["null","array"], ["null","object"]): tfdoc files never use null.
func disallowNull(s *jsonschema.Schema) {
	if s == nil {
		return
	}
	if len(s.Types) == 2 && s.Types[0] == "null" {
		s.Type, s.Types = s.Types[1], nil
	}
	for _, c := range s.Properties {
		disallowNull(c)
	}
	disallowNull(s.Items)
	disallowNull(s.AdditionalProperties)
}

// at walks a schema by property names; "[]" steps into array items and
// "{}" into map values.
func at(s *jsonschema.Schema, path ...string) (*jsonschema.Schema, error) {
	cur := s
	for _, p := range path {
		var next *jsonschema.Schema
		switch p {
		case "[]":
			next = cur.Items
		case "{}":
			next = cur.AdditionalProperties
		default:
			next = cur.Properties[p]
		}
		if next == nil {
			return nil, fmt.Errorf("no schema at %v (step %q)", path, p)
		}
		cur = next
	}
	return cur, nil
}

type refinement struct {
	path    []string
	enum    []any
	pattern string
	min     *float64
	max     *float64
	minItem *int
}

func p(path ...string) []string { return path }

func refine(k Kind, s *jsonschema.Schema) error {
	zero, hundred, one := 0.0, 100.0, 1
	var rs []refinement
	switch k {
	case KindConfig:
		rs = []refinement{
			{path: p("environments"), minItem: &one},
			{path: p("environments", "[]", "name"), pattern: envPattern},
			{path: p("services", "[]"), pattern: idPattern},
			{path: p("publish", "target"), enum: []any{"github_pages", "s3"}},
		}
	case KindSections:
		rs = []refinement{
			{path: p("chapters"), minItem: &one},
			{path: p("chapters", "[]", "id"), pattern: idPattern},
			{path: p("chapters", "[]", "required_facts", "[]"), pattern: idPattern},
		}
	case KindMapping:
		rs = []refinement{
			{path: p("resources", "[]", "provider"), pattern: `^[a-z0-9-]+/[a-z0-9-]+$`},
			{path: p("resources", "[]", "type"), pattern: idPattern},
			{path: p("resources", "[]", "service"), pattern: idPattern},
			{path: p("resources", "[]", "attributes", "[]", "chapter"), pattern: idPattern},
			{path: p("resources", "[]", "attributes", "[]", "fact"), pattern: idPattern},
			{path: p("derived", "[]", "service"), pattern: idPattern},
			{path: p("derived", "[]", "chapter"), pattern: idPattern},
			{path: p("derived", "[]", "fact"), pattern: idPattern},
			{path: p("derived", "[]", "op"), enum: []any{"distinct_count", "count", "all", "any"}},
			{path: p("derived", "[]", "of"), pattern: factIDPattern},
			{path: p("not_applicable", "[]", "service"), pattern: idPattern},
			{path: p("not_applicable", "[]", "chapter"), pattern: idPattern},
			{path: p("required_facts", "[]", "service"), pattern: idPattern},
			{path: p("required_facts", "[]", "chapter"), pattern: idPattern},
			{path: p("required_facts", "[]", "facts", "[]"), pattern: idPattern},
		}
	case KindSLA:
		rs = []refinement{
			{path: p("services", "[]", "service"), pattern: idPattern},
			{path: p("services", "[]", "source_url"), pattern: httpsPattern},
			{path: p("services", "[]", "select"), enum: []any{"first", "all"}},
			{path: p("services", "[]", "commitments", "[]", "uptime_percent"), min: &zero, max: &hundred},
			{path: p("services", "[]", "commitments", "[]", "source_url"), pattern: httpsPattern},
			{path: p("services", "[]", "commitments", "[]", "checked_last_updated"), pattern: datePattern},
			{path: p("services", "[]", "commitments", "[]", "when", "[]", "fact"), pattern: factIDPattern},
			{path: p("services", "[]", "commitments", "[]", "when", "[]", "op"), enum: []any{"eq", "ne", "gt", "gte", "lt", "lte", "in", "exists"}},
		}
	case KindFacts:
		rs = []refinement{
			{path: p("env"), pattern: envPattern},
			{path: p("service"), pattern: idPattern},
			{path: p("chapters", "{}", "{}", "status"), enum: []any{"unknown"}},
			{path: p("chapters", "{}", "{}", "origin"), enum: []any{"static", "plan", "derived", "sla_catalog"}},
		}
	case KindFrontMatter:
		rs = []refinement{
			{path: p("env"), pattern: envPattern},
			{path: p("service"), pattern: idPattern},
			{path: p("chapters", "{}"), enum: []any{"accepted", "proposed", "draft"}},
		}
	}
	for _, r := range rs {
		node, err := at(s, r.path...)
		if err != nil {
			return err
		}
		if r.enum != nil {
			node.Enum = r.enum
		}
		if r.pattern != "" {
			node.Pattern = r.pattern
		}
		if r.min != nil {
			node.Minimum = r.min
		}
		if r.max != nil {
			node.Maximum = r.max
		}
		if r.minItem != nil {
			node.MinItems = r.minItem
		}
	}
	return nil
}
