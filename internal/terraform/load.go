package terraform

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

var resourceMeta = map[string]bool{"count": true, "for_each": true, "provider": true, "depends_on": true}
var resourceMetaBlocks = map[string]bool{"lifecycle": true, "provisioner": true, "connection": true}

type loader struct {
	repoRoot string
	parser   *hclparse.Parser
	modules  map[string]*module
	remote   map[string]string // module key -> dir from .terraform/modules/modules.json
	res      *Result
}

// Load evaluates the environment's root module and every local module it calls.
func Load(env Env) (*Result, error) {
	l := &loader{
		repoRoot: env.RepoRoot,
		parser:   hclparse.NewParser(),
		modules:  map[string]*module{},
		res:      &Result{},
	}
	root := path.Clean(filepath.ToSlash(env.Root))
	l.remote = readModulesManifest(env.RepoRoot, root)
	mod, err := l.module(root)
	if err != nil {
		return nil, err
	}
	explicit, err := l.tfvars(root, env.Tfvars)
	if err != nil {
		return nil, err
	}
	s := &scope{mod: mod}
	s.vars = bindVariables(mod, explicit)
	bindLocals(s)
	l.walk(s, "", "", nil)
	sort.SliceStable(l.res.Instances, func(i, j int) bool { return l.res.Instances[i].Address < l.res.Instances[j].Address })
	for _, m := range l.modules {
		for f := range m.comments {
			l.res.Files = append(l.res.Files, f)
		}
	}
	sort.Strings(l.res.Files)
	return l.res, nil
}

func (l *loader) module(dir string) (*module, error) {
	if m, ok := l.modules[dir]; ok {
		return m, nil
	}
	m, err := loadModule(l.parser, l.repoRoot, dir)
	if err != nil {
		return nil, err
	}
	l.modules[dir] = m
	return m, nil
}

func (l *loader) warn(format string, args ...any) {
	l.res.Warnings = append(l.res.Warnings, fmt.Sprintf(format, args...))
}

// tfvars loads variable values in Terraform's order: terraform.tfvars,
// *.auto.tfvars in lexical order, then the configured files in order.
func (l *loader) tfvars(root string, files []string) (map[string]binding, error) {
	var ordered []string
	if exists(filepath.Join(l.repoRoot, filepath.FromSlash(root), "terraform.tfvars")) {
		ordered = append(ordered, path.Join(root, "terraform.tfvars"))
	}
	auto, _ := filepath.Glob(filepath.Join(l.repoRoot, filepath.FromSlash(root), "*.auto.tfvars"))
	sort.Strings(auto)
	for _, a := range auto {
		ordered = append(ordered, path.Join(root, filepath.Base(a)))
	}
	for _, f := range files {
		ordered = append(ordered, path.Clean(filepath.ToSlash(f)))
	}
	out := map[string]binding{}
	empty := &scope{mod: &module{}}
	for _, rel := range ordered {
		src, err := os.ReadFile(filepath.Join(l.repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		file, diags := l.parser.ParseHCL(src, rel)
		if diags.HasErrors() {
			return nil, fmt.Errorf("parse %s: %s", rel, diags.Error())
		}
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			return nil, fmt.Errorf("parse %s: not native HCL syntax", rel)
		}
		for name, a := range body.Attributes {
			val, _ := empty.eval(a.Expr)
			out[name] = binding{val: val, org: &origin{expr: a.Expr, sc: empty}}
		}
	}
	return out, nil
}

// walk records the resources of the module in s and recurses into module calls.
func (l *loader) walk(s *scope, prefix, modKey string, inherited map[string]string) {
	providers := map[string]string{}
	for k, v := range inherited {
		providers[k] = v
	}
	for k, v := range s.mod.providers {
		providers[k] = v
	}
	for _, r := range s.mod.resources {
		l.resource(s, prefix, r, providers)
	}
	for _, c := range s.mod.calls {
		l.call(s, prefix, modKey, c, providers)
	}
}

type instanceKey struct {
	suffix string // address suffix, e.g. ["data"] or [0]
	sc     *scope
}

// expand returns one scope per instance of a block with count or for_each.
func (l *loader) expand(s *scope, forEach, count hclsyntax.Expression, what string) ([]instanceKey, bool) {
	switch {
	case forEach != nil:
		v, known := s.eval(forEach)
		if !known || v.IsNull() || !(v.Type().IsMapType() || v.Type().IsObjectType() || v.Type().IsSetType()) {
			l.warn("%s: for_each cannot be evaluated statically; its instances are skipped", what)
			return nil, false
		}
		var keys []instanceKey
		for it := v.ElementIterator(); it.Next(); {
			k, val := it.Element()
			if v.Type().IsSetType() {
				k = val
			}
			if k.Type() != cty.String {
				l.warn("%s: for_each key is not a string; its instances are skipped", what)
				return nil, false
			}
			b := binding{val: val, org: &origin{expr: forEach, sc: s, steps: []step{{key: k}}}}
			keys = append(keys, instanceKey{suffix: fmt.Sprintf("[%q]", k.AsString()), sc: s.withEach(k, b)})
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i].suffix < keys[j].suffix })
		return keys, true
	case count != nil:
		v, known := s.eval(count)
		if !known || v.IsNull() || v.Type() != cty.Number {
			l.warn("%s: count cannot be evaluated statically; its instances are skipped", what)
			return nil, false
		}
		n, _ := v.AsBigFloat().Int64()
		keys := make([]instanceKey, 0, n)
		for i := 0; i < int(n); i++ {
			keys = append(keys, instanceKey{suffix: fmt.Sprintf("[%d]", i), sc: s.withCount(i)})
		}
		return keys, true
	}
	return []instanceKey{{sc: s}}, true
}

func (l *loader) resource(s *scope, prefix string, r *resourceBlock, providers map[string]string) {
	base := r.typ + "." + r.name
	if prefix != "" {
		base = prefix + "." + base
	}
	keys, _ := l.expand(s, r.forEach, r.count, base)
	for _, k := range keys {
		inst := Instance{
			Address:  base + k.suffix,
			Module:   prefix,
			Type:     r.typ,
			Name:     r.name,
			Provider: s.mod.providerSource(r, providers),
			Range:    r.rng,
		}
		inst.Attrs = l.attributes(k.sc, r.body, "", "", true)
		l.res.Instances = append(l.res.Instances, inst)
	}
}

// attributes evaluates the attributes of body and its nested blocks.
func (l *loader) attributes(s *scope, body *hclsyntax.Body, pathPrefix, indexedPrefix string, top bool) []Attribute {
	names := make([]string, 0, len(body.Attributes))
	for name := range body.Attributes {
		if top && resourceMeta[name] {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	var out []Attribute
	for _, name := range names {
		a := body.Attributes[name]
		val, known := s.eval(a.Expr)
		out = append(out, Attribute{
			Path:        join(pathPrefix, name),
			IndexedPath: join(indexedPrefix, name),
			Value:       val,
			Known:       known,
			Source:      sourceOf(a.Expr, s, nil),
			Range:       a.SrcRange,
			Note:        s.mod.comments[a.SrcRange.Filename].note(a.SrcRange.Start.Line),
		})
	}
	seen := map[string]int{}
	for _, b := range body.Blocks {
		if top && resourceMetaBlocks[b.Type] {
			continue
		}
		if b.Type == "dynamic" {
			l.warn("%s: dynamic blocks are not evaluated; their attributes are not documented", b.DefRange().String())
			continue
		}
		i := seen[b.Type]
		seen[b.Type] = i + 1
		out = append(out, l.attributes(s, b.Body, join(pathPrefix, b.Type), fmt.Sprintf("%s[%d]", join(indexedPrefix, b.Type), i), false)...)
	}
	return out
}

func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

func (l *loader) call(s *scope, prefix, modKey string, c *moduleCall, providers map[string]string) {
	base := "module." + c.name
	if prefix != "" {
		base = prefix + "." + base
	}
	key := c.name
	if modKey != "" {
		key = modKey + "." + c.name
	}
	dir, ok := l.moduleDir(s.mod.dir, key, c)
	if !ok {
		l.warn("%s: module source %q is not local and not downloaded under .terraform/modules; its resources are skipped", base, c.source)
		return
	}
	child, err := l.module(dir)
	if err != nil {
		l.warn("%s: %v", base, err)
		return
	}
	keys, _ := l.expand(s, c.forEach, c.count, base)
	for _, k := range keys {
		explicit := map[string]binding{}
		for name, a := range c.inputs {
			val, _ := k.sc.eval(a.Expr)
			explicit[name] = binding{val: val, org: &origin{expr: a.Expr, sc: k.sc}}
		}
		cs := &scope{mod: child}
		cs.vars = bindVariables(child, explicit)
		bindLocals(cs)
		l.walk(cs, base+k.suffix, key, providers)
	}
}

func (l *loader) moduleDir(parentDir, key string, c *moduleCall) (string, bool) {
	if strings.HasPrefix(c.source, "./") || strings.HasPrefix(c.source, "../") {
		return path.Clean(path.Join(parentDir, c.source)), true
	}
	if dir, ok := l.remote[key]; ok {
		return dir, true
	}
	return "", false
}

// readModulesManifest reads .terraform/modules/modules.json written by
// terraform init, mapping module keys to downloaded directories.
func readModulesManifest(repoRoot, root string) map[string]string {
	out := map[string]string{}
	data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(root), ".terraform", "modules", "modules.json"))
	if err != nil {
		return out
	}
	var manifest struct {
		Modules []struct {
			Key string `json:"Key"`
			Dir string `json:"Dir"`
		} `json:"Modules"`
	}
	if json.Unmarshal(data, &manifest) != nil {
		return out
	}
	for _, m := range manifest.Modules {
		if m.Key != "" {
			out[m.Key] = path.Clean(path.Join(root, filepath.ToSlash(m.Dir)))
		}
	}
	return out
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
