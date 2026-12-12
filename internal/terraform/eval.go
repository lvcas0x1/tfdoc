package terraform

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/typeexpr"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

// step is one traversal step used to locate a value inside an expression.
type step struct {
	name string    // attribute name
	key  cty.Value // index key when name is empty
}

// origin points at the expression that defines a value, evaluated in sc.
// steps descend into that expression (for example each.value -> [key]).
type origin struct {
	expr  hclsyntax.Expression
	sc    *scope
	steps []step
}

type binding struct {
	val cty.Value
	org *origin
}

type scope struct {
	mod    *module
	vars   map[string]binding
	locals map[string]binding
	each   *binding  // each.value; nil outside for_each
	key    cty.Value // each.key
	count  *cty.Value
}

func (s *scope) withEach(key cty.Value, val binding) *scope {
	c := *s
	c.each, c.key, c.count = &val, key, nil
	return &c
}

func (s *scope) withCount(i int) *scope {
	c := *s
	v := cty.NumberIntVal(int64(i))
	c.count, c.each = &v, nil
	return &c
}

var reservedRoots = map[string]bool{"var": true, "local": true, "each": true, "count": true, "path": true, "terraform": true, "self": true}

// evalCtx builds the evaluation context for expr. Roots that tfdoc cannot
// know statically (resources, data sources, module outputs) are unknown.
func (s *scope) evalCtx(expr hcl.Expression) *hcl.EvalContext {
	vars := map[string]cty.Value{
		"var":       objectOf(s.vars),
		"local":     objectOf(s.locals),
		"path":      cty.ObjectVal(map[string]cty.Value{"module": cty.StringVal(s.mod.dir), "root": cty.StringVal("."), "cwd": cty.StringVal(".")}),
		"terraform": cty.ObjectVal(map[string]cty.Value{"workspace": cty.StringVal("default")}),
	}
	if s.each != nil {
		vars["each"] = cty.ObjectVal(map[string]cty.Value{"key": s.key, "value": s.each.val})
	}
	if s.count != nil {
		vars["count"] = cty.ObjectVal(map[string]cty.Value{"index": *s.count})
	}
	for _, t := range expr.Variables() {
		root := t.RootName()
		if _, ok := vars[root]; !ok && !reservedRoots[root] {
			vars[root] = cty.DynamicVal
		}
	}
	return &hcl.EvalContext{Variables: vars, Functions: functions}
}

func objectOf(m map[string]binding) cty.Value {
	if len(m) == 0 {
		return cty.EmptyObjectVal
	}
	vals := make(map[string]cty.Value, len(m))
	for k, b := range m {
		vals[k] = b.val
	}
	return cty.ObjectVal(vals)
}

// eval evaluates expr; known is false when it has errors or unknown parts.
func (s *scope) eval(expr hclsyntax.Expression) (cty.Value, bool) {
	v, diags := expr.Value(s.evalCtx(expr))
	if diags.HasErrors() {
		return cty.DynamicVal, false
	}
	return v, v.IsWhollyKnown()
}

// bindVariables binds module variables from explicit values (tfvars or module
// inputs), then defaults, converting to the declared type.
func bindVariables(mod *module, explicit map[string]binding) map[string]binding {
	out := map[string]binding{}
	for name, v := range mod.variables {
		b, ok := explicit[name]
		if !ok {
			if v.def != nil {
				val, _ := (&scope{mod: mod}).eval(v.def)
				b = binding{val: val, org: &origin{expr: v.def, sc: &scope{mod: mod}}}
			} else {
				b = binding{val: cty.DynamicVal}
			}
		}
		b.val = convertToType(v, b.val)
		out[name] = b
	}
	return out
}

func convertToType(v *variable, val cty.Value) cty.Value {
	if v.typeExpr == nil || !val.IsWhollyKnown() || val.IsNull() {
		return val
	}
	ty, defaults, diags := typeexpr.TypeConstraintWithDefaults(v.typeExpr)
	if diags.HasErrors() {
		return val
	}
	if defaults != nil {
		val = defaults.Apply(val)
	}
	if c, err := convert.Convert(val, ty); err == nil {
		return c
	}
	return val
}

// bindLocals evaluates locals in dependency order; cycles and locals that
// depend on unknown values become unknown.
func bindLocals(s *scope) {
	s.locals = map[string]binding{}
	pending := append([]string(nil), s.mod.localKeys...)
	for len(pending) > 0 {
		var next []string
		for _, name := range pending {
			attr := s.mod.locals[name]
			if !localDepsReady(attr.Expr, s.locals, s.mod) {
				next = append(next, name)
				continue
			}
			val, _ := s.eval(attr.Expr)
			s.locals[name] = binding{val: val, org: &origin{expr: attr.Expr, sc: s}}
		}
		if len(next) == len(pending) {
			for _, name := range next {
				s.locals[name] = binding{val: cty.DynamicVal}
			}
			return
		}
		pending = next
	}
}

func localDepsReady(expr hclsyntax.Expression, done map[string]binding, mod *module) bool {
	for _, t := range expr.Variables() {
		if t.RootName() != "local" || len(t) < 2 {
			continue
		}
		attr, ok := t[1].(hcl.TraverseAttr)
		if !ok {
			continue
		}
		if _, declared := mod.locals[attr.Name]; !declared {
			continue
		}
		if _, ok := done[attr.Name]; !ok {
			return false
		}
	}
	return true
}

// sourceOf returns the range where the effective value of expr is defined,
// following var.*, local.*, and each.value references and descending into
// object and tuple literals.
func sourceOf(expr hclsyntax.Expression, s *scope, steps []step) hcl.Range {
	for depth := 0; depth < 64; depth++ {
		switch e := expr.(type) {
		case *hclsyntax.TemplateWrapExpr:
			expr = e.Wrapped
			continue
		case *hclsyntax.ScopeTraversalExpr:
			org, rest := lookupTraversal(e.Traversal, s)
			if org == nil {
				return expr.Range()
			}
			expr, s = org.expr, org.sc
			steps = append(append(append([]step(nil), org.steps...), rest...), steps...)
			continue
		case *hclsyntax.ObjectConsExpr:
			if len(steps) == 0 {
				return expr.Range()
			}
			found := false
			for _, item := range e.Items {
				if keyMatches(item.KeyExpr, steps[0]) {
					expr, steps, found = item.ValueExpr, steps[1:], true
					break
				}
			}
			if !found {
				return expr.Range()
			}
			continue
		case *hclsyntax.TupleConsExpr:
			if len(steps) == 0 || steps[0].name != "" || steps[0].key.Type() != cty.Number {
				return expr.Range()
			}
			i, _ := steps[0].key.AsBigFloat().Int64()
			if i < 0 || int(i) >= len(e.Exprs) {
				return expr.Range()
			}
			expr, steps = e.Exprs[i], steps[1:]
			continue
		}
		return expr.Range()
	}
	return expr.Range()
}

// lookupTraversal resolves the binding a traversal starts from and returns
// the remaining steps after it.
func lookupTraversal(t hcl.Traversal, s *scope) (*origin, []step) {
	if len(t) < 2 || s == nil {
		return nil, nil
	}
	attr, ok := t[1].(hcl.TraverseAttr)
	if !ok {
		return nil, nil
	}
	var b binding
	switch t.RootName() {
	case "var":
		b, ok = s.vars[attr.Name]
	case "local":
		b, ok = s.locals[attr.Name]
	case "each":
		if attr.Name != "value" || s.each == nil {
			return nil, nil
		}
		b, ok = *s.each, true
	default:
		return nil, nil
	}
	if !ok || b.org == nil {
		return nil, nil
	}
	return b.org, traversalSteps(t[2:])
}

func traversalSteps(t hcl.Traversal) []step {
	var out []step
	for _, tr := range t {
		switch x := tr.(type) {
		case hcl.TraverseAttr:
			out = append(out, step{name: x.Name})
		case hcl.TraverseIndex:
			out = append(out, step{key: x.Key})
		default:
			return out
		}
	}
	return out
}

func keyMatches(keyExpr hclsyntax.Expression, st step) bool {
	var key string
	if kw := hcl.ExprAsKeyword(keyExpr); kw != "" {
		key = kw
	} else {
		v, d := keyExpr.Value(nil)
		if d.HasErrors() || !v.IsKnown() || v.IsNull() || v.Type() != cty.String {
			return false
		}
		key = v.AsString()
	}
	if st.name != "" {
		return key == st.name
	}
	return st.key.Type() == cty.String && st.key.AsString() == key
}
