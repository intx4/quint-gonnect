package gen

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// scope is where an expression is evaluated. The same definition means different
// variables in different instances of its module.
type scope struct {
	namespaces []string        // innermost first, as quint lists them; they prefix variable names in traces
	instances  []int           // ids of the instance declarations entered, outermost first
	entries    []int           // for each instance, the expression that entered it
	args       map[int]operand // what the callers passed for operator parameters, by parameter id
}

// operand is an argument with the scope of the call that it was written in.
type operand struct {
	expr *expr
	in   scope
}

// enter returns the scope of def's body, for a use of def in expression at. This is quint's own rule: only a
// definition that comes from an instance changes the namespaces, so the variables
// of a module imported without constants keep their bare names.
func (s scope) enter(def *decl, at int) scope {
	if from := def.ImportedFrom; from != nil && from.Kind == "instance" {
		s.namespaces = def.Namespaces
		s.instances = append(slices.Clip(s.instances), from.ID)
		s.entries = append(slices.Clip(s.entries), at)
	}
	return s
}

func (s scope) traceName(name string) string {
	parts := slices.Clone(s.namespaces)
	slices.Reverse(parts)
	return strings.Join(append(parts, name), "::")
}

// stateVar is a variable as it shows up in traces.
type stateVar struct {
	*decl
	name  string // in traces
	short string // name without the main module's own prefix
	scope scope
	// Some definition that led to the variable assigns it, as opposed to only
	// reading it.
	assigned bool
}

// stateVars lists the variables that the definitions called roots can reach,
// which are the ones that quint puts into traces.
func stateVars(p *ir, src *sources, main *module, roots []*decl) ([]stateVar, error) {
	var vars []stateVar
	var problems []error
	seen := map[string]bool{}
	assigned := map[string]bool{}

	// visit returns the scope of def, and whether this is the first visit.
	visit := func(def *decl, at int, s scope) (scope, bool) {
		s = s.enter(def, at)
		key := fmt.Sprint(def.ID, s.namespaces, s.instances)
		first := !seen[key]
		seen[key] = true
		if first && p.exportsInstance(def) {
			problems = append(problems, fmt.Errorf("%s: %s reaches this module through an `export` of an instance of module %s, "+
				"and quint loses the constants of an exported instance.\n  Instantiate %s in the module that uses it",
				src.at(at), def.Name, p.home(def).Name, p.home(def).Name))
		}
		return s, first
	}
	var walk func(e *expr, s scope)
	walk = func(e *expr, s scope) {
		if e == nil {
			return
		}
		if def := p.lookup(e.ID); def != nil && (e.Kind == "name" || e.Kind == "app") {
			switch inner, first := visit(def, e.ID, s); {
			case !first:
			case def.Kind == "var":
				name := inner.traceName(def.Name)
				vars = append(vars, stateVar{decl: def, name: name, short: strings.TrimPrefix(name, main.Name+"::"), scope: inner})
			case def.Kind == "def":
				walk(def.Expr, inner)
			}
		}
		if e.Opcode == "assign" {
			if def := p.lookup(e.Args[0].ID); def != nil {
				assigned[s.enter(def, e.Args[0].ID).traceName(def.Name)] = true
			}
		}
		for _, arg := range e.Args {
			walk(arg, s)
		}
		if e.Opdef != nil {
			walk(e.Opdef.Expr, s)
		}
		walk(e.Expr, s)
	}
	for _, root := range roots {
		if inner, first := visit(root, root.ID, scope{}); first {
			walk(root.Expr, inner)
		}
	}
	for i := range vars {
		vars[i].assigned = assigned[vars[i].name]
	}

	// The main module first, then one group for each instance, in source order.
	slices.SortStableFunc(vars, func(a, b stateVar) int {
		return cmp.Or(
			slices.Compare(a.scope.namespaces, b.scope.namespaces),
			cmp.Compare(a.ID, b.ID))
	})
	byName := map[string]stateVar{}
	for _, v := range vars {
		other, clash := byName[v.name]
		switch {
		case !clash:
			byName[v.name] = v
		case other.ID != v.ID:
			problems = append(problems, fmt.Errorf("%s and %s: traces call both of these variables %s; rename one of them",
				src.at(other.ID), src.at(v.ID), v.name))
		default:
			inner := v.scope.instances[len(v.scope.instances)-1]
			problems = append(problems, fmt.Errorf("%s: the module with this instance is itself instantiated more than once, "+
				"and quint keeps only one variable %s for all of them.\n  Instantiate module %s in the main module instead",
				src.at(inner), v.name, p.home(v.decl).Name))
		}
	}
	return vars, errors.Join(problems...)
}

// home returns the module that declares def, or nil for a local definition.
func (p *ir) home(def *decl) *module {
	i := slices.IndexFunc(p.Modules, func(m module) bool {
		return slices.ContainsFunc(m.Declarations, func(d *decl) bool { return d.ID == def.ID })
	})
	if i < 0 {
		return nil
	}
	return &p.Modules[i]
}

func (p *ir) module(name string) *module {
	i := slices.IndexFunc(p.Modules, func(m module) bool { return m.Name == name })
	if i < 0 {
		return nil
	}
	return &p.Modules[i]
}

// exportsInstance reports whether def was imported from a module that is not its
// own and that gets at it through an instance.
func (p *ir) exportsInstance(def *decl) bool {
	if def.ImportedFrom == nil {
		return false
	}
	home := p.home(def)
	if home == nil || home.Name == def.ImportedFrom.ProtoName {
		return false
	}
	return slices.ContainsFunc(p.closure(def.ImportedFrom.ProtoName), func(m *module) bool {
		return slices.ContainsFunc(m.Declarations, func(d *decl) bool { return d.Kind == "instance" && d.ProtoName == home.Name })
	})
}

// closure returns the module with that name and all that it imports, directly or
// through others.
func (p *ir) closure(name string) []*module {
	var found []*module
	queue := []string{name}
	for len(queue) > 0 {
		m := p.module(queue[0])
		queue = queue[1:]
		if m == nil || slices.Contains(found, m) {
			continue
		}
		found = append(found, m)
		for _, d := range m.Declarations {
			if d.Kind == "instance" || d.Kind == "import" {
				queue = append(queue, d.ProtoName)
			}
		}
	}
	return found
}

// root finds a definition that quint would find under this name in the main
// module: its own, or one of a module that it imports.
func (p *ir) root(main *module, name string) (*decl, error) {
	find := func(m *module, name string) *decl {
		i := slices.IndexFunc(m.Declarations, func(d *decl) bool { return d.Kind == "def" && d.Name == name })
		if i < 0 {
			return nil
		}
		return m.Declarations[i]
	}
	if def := find(main, name); def != nil {
		return def, nil
	}
	for _, from := range main.Declarations {
		if from.Kind != "import" && from.Kind != "instance" {
			continue
		}
		qualifier := from.QualifiedName
		if from.Kind == "import" && from.DefName == "" {
			qualifier = cmp.Or(qualifier, from.ProtoName)
		}
		local, ok := name, true
		if qualifier != "" {
			local, ok = strings.CutPrefix(name, qualifier+"::")
		}
		if from.DefName != "" && from.DefName != "*" && from.DefName != local {
			ok = false
		}
		proto := p.module(from.ProtoName)
		if !ok || proto == nil {
			continue
		}
		if def := find(proto, local); def != nil {
			imported := *def
			imported.ImportedFrom = from
			if from.Kind == "instance" {
				imported.Namespaces = []string{cmp.Or(from.QualifiedName, from.ProtoName), main.Name}
			}
			return &imported, nil
		}
	}
	return nil, fmt.Errorf("module %s has no action %s; define it there, or import it from the module that defines it", main.Name, name)
}

// ambiguousActions rejects a name that stands for several actions. Quint records
// the bare name, without a module or an instance.
func ambiguousActions(src *sources, actions []action) error {
	var problems []error
	for _, a := range actions {
		if a.paths == nil {
			continue
		}
		first := a.paths[0].taken
		for _, o := range a.paths[1:] {
			t := o.taken
			if t.def.ID != first.def.ID {
				problems = append(problems, fmt.Errorf("%s and %s: these are two different actions, but traces call both of them %s; rename one of them",
					src.at(first.def.ID), src.at(t.def.ID), a.name))
				break
			}
			if !slices.Equal(t.instances, first.instances) {
				problems = append(problems, fmt.Errorf("%s and %s: these calls of action %s go to different instances of its module, "+
					"and traces call both of them %s.\n  Give each instance an action of its own in the main module, and let step call that:\n    %s",
					src.at(first.divergence(t)), src.at(t.divergence(first)), a.name, a.name, wrapper(first, t)))
				break
			}
		}
	}
	return errors.Join(problems...)
}

// divergence returns the call that led t to another instance than other.
func (t taken) divergence(other taken) int {
	for i, id := range t.instances {
		if i >= len(other.instances) || other.instances[i] != id {
			return t.entries[i]
		}
	}
	return t.at
}

// wrapper is Quint code for an action that names the instance of one of the calls.
func wrapper(a, b taken) string {
	t := a
	if len(t.namespaces) == 0 { // the module itself, not an instance
		t = b
	}
	params := ""
	if t.hasParams() {
		names := make([]string, len(t.def.Expr.Params))
		for i, p := range t.def.Expr.Params {
			names[i] = p.Name
		}
		params = "(" + strings.Join(names, ", ") + ")"
	}
	return fmt.Sprintf("action %[1]s_%[2]s%[3]s = %[1]s::%[2]s%[3]s", t.namespaces[0], t.def.Name, params)
}

// checkFieldNames rejects variables that cannot each have a field of State.
func checkFieldNames(src *sources, vars []stateVar) error {
	var problems []error
	owners := map[string]stateVar{}
	for _, v := range vars {
		name := exported(v.short)
		if other, clash := owners[name]; clash {
			problems = append(problems, fmt.Errorf("%s and %s: state variables %s and %s both need the State field %s; rename one of them, or the qualifier of an import",
				src.at(other.ID), src.at(v.ID), other.name, v.name, name))
			continue
		}
		owners[name] = v
	}
	return errors.Join(problems...)
}

// findVar finds a variable by its name in traces, or else by that name without
// the prefix of the main module.
func findVar(vars []stateVar, name string) int {
	if i := slices.IndexFunc(vars, func(v stateVar) bool { return v.name == name }); i >= 0 {
		return i
	}
	return slices.IndexFunc(vars, func(v stateVar) bool { return v.short == name })
}

// bind returns s with the parameters of a lambda bound to args.
func (s scope) bind(lambda *expr, args []operand) scope {
	s.args = maps.Clone(s.args)
	if s.args == nil {
		s.args = map[int]operand{}
	}
	for i, arg := range args {
		if i < len(lambda.Params) {
			s.args[lambda.Params[i].ID] = arg
		}
	}
	return s
}
