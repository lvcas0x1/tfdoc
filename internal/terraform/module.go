package terraform

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

type variable struct {
	name     string
	typeExpr hcl.Expression
	def      hclsyntax.Expression
}

type moduleCall struct {
	name    string
	source  string
	version string
	forEach hclsyntax.Expression
	count   hclsyntax.Expression
	inputs  map[string]*hclsyntax.Attribute
	rng     hcl.Range
}

type resourceBlock struct {
	typ      string
	name     string
	body     *hclsyntax.Body
	forEach  hclsyntax.Expression
	count    hclsyntax.Expression
	provider string // local provider name from the provider meta-argument
	rng      hcl.Range
}

type module struct {
	dir       string // repository-relative, slash separated
	variables map[string]*variable
	locals    map[string]*hclsyntax.Attribute
	localKeys []string
	calls     []*moduleCall
	resources []*resourceBlock
	providers map[string]string   // local name -> source
	comments  map[string]comments // file -> comments
}

var moduleMeta = map[string]bool{"source": true, "version": true, "providers": true, "depends_on": true, "for_each": true, "count": true}

// loadModule parses every .tf file directly in dir (repository-relative).
func loadModule(p *hclparse.Parser, repoRoot, dir string) (*module, error) {
	entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(dir)))
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".tf") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	m := &module{
		dir:       dir,
		variables: map[string]*variable{},
		locals:    map[string]*hclsyntax.Attribute{},
		providers: map[string]string{},
		comments:  map[string]comments{},
	}
	for _, f := range files {
		rel := path.Join(dir, f)
		src, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		file, diags := p.ParseHCL(src, rel)
		if diags.HasErrors() {
			return nil, fmt.Errorf("parse %s: %s", rel, diags.Error())
		}
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			return nil, fmt.Errorf("parse %s: not native HCL syntax", rel)
		}
		m.comments[rel] = lexComments(src, rel)
		if err := m.addBody(body); err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
	}
	return m, nil
}

func (m *module) addBody(body *hclsyntax.Body) error {
	for _, b := range body.Blocks {
		switch b.Type {
		case "variable":
			if len(b.Labels) != 1 {
				continue
			}
			v := &variable{name: b.Labels[0]}
			if a, ok := b.Body.Attributes["default"]; ok {
				v.def = a.Expr
			}
			if a, ok := b.Body.Attributes["type"]; ok {
				v.typeExpr = a.Expr
			}
			m.variables[v.name] = v
		case "locals":
			names := make([]string, 0, len(b.Body.Attributes))
			for name := range b.Body.Attributes {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				m.locals[name] = b.Body.Attributes[name]
				m.localKeys = append(m.localKeys, name)
			}
		case "module":
			if len(b.Labels) != 1 {
				continue
			}
			c := &moduleCall{name: b.Labels[0], inputs: map[string]*hclsyntax.Attribute{}, rng: b.DefRange()}
			for name, a := range b.Body.Attributes {
				switch name {
				case "source":
					c.source = literalString(a.Expr)
				case "version":
					c.version = literalString(a.Expr)
				case "for_each":
					c.forEach = a.Expr
				case "count":
					c.count = a.Expr
				}
				if !moduleMeta[name] {
					c.inputs[name] = a
				}
			}
			m.calls = append(m.calls, c)
		case "resource":
			if len(b.Labels) != 2 {
				continue
			}
			r := &resourceBlock{typ: b.Labels[0], name: b.Labels[1], body: b.Body, rng: b.DefRange()}
			if a, ok := b.Body.Attributes["for_each"]; ok {
				r.forEach = a.Expr
			}
			if a, ok := b.Body.Attributes["count"]; ok {
				r.count = a.Expr
			}
			if a, ok := b.Body.Attributes["provider"]; ok {
				if t, d := hcl.AbsTraversalForExpr(a.Expr); !d.HasErrors() && len(t) > 0 {
					r.provider = t.RootName()
				}
			}
			m.resources = append(m.resources, r)
		case "terraform":
			for _, tb := range b.Body.Blocks {
				if tb.Type != "required_providers" {
					continue
				}
				for name, a := range tb.Body.Attributes {
					v, d := a.Expr.Value(nil)
					if d.HasErrors() || !v.IsKnown() || v.IsNull() || !v.Type().IsObjectType() {
						continue
					}
					if v.Type().HasAttribute("source") {
						if s := v.GetAttr("source"); s.IsKnown() && !s.IsNull() && s.Type() == cty.String {
							m.providers[name] = normalizeSource(s.AsString())
						}
					}
				}
			}
		}
	}
	return nil
}

// normalizeSource drops the default registry host: registry.terraform.io/hashicorp/aws -> hashicorp/aws.
func normalizeSource(s string) string {
	s = strings.ToLower(s)
	return strings.TrimPrefix(s, "registry.terraform.io/")
}

func literalString(e hclsyntax.Expression) string {
	v, d := e.Value(nil)
	if d.HasErrors() || !v.IsKnown() || v.IsNull() || v.Type() != cty.String {
		return ""
	}
	return v.AsString()
}

// providerSource returns the provider source of a resource type in this module.
func (m *module) providerSource(r *resourceBlock, inherited map[string]string) string {
	local := r.provider
	if local == "" {
		local, _, _ = strings.Cut(r.typ, "_")
	}
	if s, ok := m.providers[local]; ok {
		return s
	}
	if s, ok := inherited[local]; ok {
		return s
	}
	return "hashicorp/" + local
}
