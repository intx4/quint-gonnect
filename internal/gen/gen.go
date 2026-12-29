// Package gen turns a Quint spec into Go types and a Driver interface with one
// method per action.
package gen

import (
	"bytes"
	"cmp"
	_ "embed"
	"errors"
	"fmt"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/template"
)

// Config selects what to generate. Empty names mean quint's defaults.
type Config struct {
	Spec             string // path, relative to the working directory, like all paths here
	Out, Package     string // as Target returns them
	Main, Init, Step string
	ActionVar        string
	Skip             []string // state variables to leave out of State
	Directive        Directive
	Quint            string // version of quint, for the runtime to compare
}

// Directive is the go:generate line that asked for the code, if one did.
type Directive struct{ File, Line string }

//go:embed template.tmpl
var source string

var tmpl = template.Must(template.New("").Funcs(template.FuncMap{
	"join": func(names []string) string { return strings.Join(names, ", ") },
	"doc": func(doc string) string {
		if doc == "" {
			return ""
		}
		return "// " + strings.ReplaceAll(strings.TrimSpace(doc), "\n", "\n// ") + "\n"
	},
}).Parse(source))

type goAction struct {
	Name, Doc, Tag string
	Params         []goParam
	Struct         string // type that carries the picks; empty if they are positional
	Sites          []site
}

// goParam is one pick, as a struct field and as a method parameter.
type goParam struct {
	goField
	Param    string
	Optional bool
}

// Generate returns the generated Go file, and notes for the author of the spec.
func Generate(cfg Config) (code []byte, notes []string, err error) {
	p, src, main, err := load(cfg)
	if err != nil {
		return nil, nil, err
	}
	found, notes, err := collect(p, src, main, cfg)
	if err != nil {
		return nil, nil, err
	}
	sigs, err := check(p, src, main, found)
	if err != nil {
		return nil, nil, err
	}
	decls, swappable, err := build(p, src, found, sigs)
	if err != nil {
		return nil, nil, err
	}
	code, err = render(cfg, src, found, decls)
	if err != nil {
		return nil, nil, err
	}
	return code, append(notes, swappable...), nil
}

// load reads the spec through quint, and finds the main module.
func load(cfg Config) (*ir, *sources, *module, error) {
	p, err := loadIR(cfg.Spec)
	if err != nil {
		return nil, nil, nil, err
	}
	name := cmp.Or(cfg.Main, strings.TrimSuffix(filepath.Base(cfg.Spec), ".qnt"))
	main := p.module(name)
	if main == nil {
		return nil, nil, nil, fmt.Errorf("%s has no module %s; pass -main", cfg.Spec, name)
	}
	src, err := loadSources(cfg.Spec)
	return p, src, main, err
}

// traceContents is what the traces of a spec hold.
type traceContents struct {
	roots        []*decl    // definitions that quint makes the traces from
	vars         []stateVar // for State: without the action variable and the skipped ones
	skipped      []string
	actionVar    string // as traces call it; empty if quint names the actions
	actions      []action
	observations []string // that a run has to look for
}

// collect finds out what the traces of the spec hold. The notes are about what
// they leave out.
func collect(p *ir, src *sources, main *module, cfg Config) (found traceContents, notes []string, err error) {
	if found.roots, err = traceRoots(p, main, cfg); err != nil {
		return found, nil, err
	}
	vars, err := stateVars(p, src, main, found.roots)
	if err != nil {
		return found, nil, err
	}
	if len(vars) == 0 {
		return found, nil, fmt.Errorf("the actions of module %s use no state variables", main.Name)
	}
	if found.observations, err = observationNames(p, src, main, vars); err != nil {
		return found, nil, err
	}
	notes = leftOutObservations(p, src, main)
	var unused []string
	for _, d := range main.Declarations {
		if d.Kind == "var" && findVar(vars, d.Name) < 0 {
			unused = append(unused, d.Name)
			notes = append(notes, fmt.Sprintf("variable %s is not in State, because no action uses it, so quint leaves it out of traces", d.Name))
		}
	}

	if cfg.ActionVar == "" {
		found.actions, err = inferActions(p, src, main, cmp.Or(cfg.Init, "init"), cmp.Or(cfg.Step, "step"))
	} else {
		var i int
		if i, found.actions, err = actionsOfVar(p, src, found.roots, vars, cfg.ActionVar); err == nil {
			found.actionVar = vars[i].name
			vars = slices.Delete(vars, i, i+1)
		}
	}
	if err != nil {
		return found, nil, err
	}
	found.skipped, err = skipVars(&vars, cfg.Skip, unused)
	found.vars = vars
	return found, notes, err
}

// actionsOfVar returns the index in vars of the variable in which the spec
// records its actions, and those actions.
func actionsOfVar(p *ir, src *sources, roots []*decl, vars []stateVar, name string) (int, []action, error) {
	i := findVar(vars, name)
	if i < 0 {
		return i, nil, fmt.Errorf("-action-var: %q is not a state variable; valid names: %s", name, strings.Join(varNames(vars), ", "))
	}
	actions, err := recordedActions(p, src, vars[i].decl)
	if err != nil {
		return i, nil, err
	}
	return i, actions, recordsEveryStep(p, src, roots, vars[i])
}

// check rejects a spec whose traces do not tell the driver exactly what a step
// did, or do not hold all that the test claims to check. It returns what each
// Driver method receives, in the order of the actions.
func check(p *ir, src *sources, main *module, found traceContents) ([]signature, error) {
	if err := skippedReads(p, src, main, found.skipped); err != nil {
		return nil, err
	}
	if err := unassignedVars(p, src, main, found.roots, found.vars); err != nil {
		return nil, err
	}
	if err := ambiguousActions(src, found.actions); err != nil {
		return nil, err
	}
	if err := checkFieldNames(src, found.vars); err != nil {
		return nil, err
	}
	if err := hiddenPicks(src, found.actions); err != nil {
		return nil, err
	}
	if err := methodNames(src, found.actions); err != nil {
		return nil, err
	}
	sigs, err := signatures(p, src, found.actions)
	if err != nil {
		return nil, err
	}
	return sigs, openTypes(p, src, found.vars, sigs)
}

// declarations is what the generated file declares for one spec in particular.
type declarations struct {
	state   goDecl
	types   []goDecl
	actions []goAction
}

// build gives the state, the actions and their types Go declarations. The notes
// are about parameters that a driver could swap.
func build(p *ir, src *sources, found traceContents, sigs []signature) (out declarations, notes []string, err error) {
	types := newGoTypes(p)
	for _, reserved := range []string{"State", "Driver", "Run"} {
		types.taken[reserved] = true
	}
	if found.actionVar != "" {
		types.taken["RunTest"] = true
	}
	for _, s := range sigs {
		if s.canNeedStruct() {
			types.taken[picksName(s)] = true
		}
	}

	if out.state, err = stateDecl(types, src, found.vars); err != nil {
		return out, nil, err
	}
	// Not in check, because a state variable without a Go type is reported first.
	if err := unattributedChanges(p, src, found.actions); err != nil {
		return out, nil, err
	}
	out.actions = make([]goAction, len(sigs))
	for i, s := range sigs {
		var swappable []string
		if out.actions[i], swappable, err = actionDecl(types, src, found.actions[i], s); err != nil {
			return out, nil, err
		}
		notes = append(notes, swappable...)
	}
	out.types = types.decls
	return out, notes, declaredNames(src, found.actions, types.taken)
}

func stateDecl(types *goTypes, src *sources, vars []stateVar) (goDecl, error) {
	state := goDecl{Name: "State", Kind: "struct"}
	for _, v := range vars {
		fields, err := types.structFields([]field{{v.short, v.TypeAnnotation}}, "")
		if err != nil {
			return state, fmt.Errorf("%s: state variable %s: %w", src.at(v.ID), v.name, err)
		}
		fields[0].Tag = v.name
		state.Fields = append(state.Fields, fields[0])
	}
	return state, nil
}

func actionDecl(types *goTypes, src *sources, a action, s signature) (out goAction, notes []string, err error) {
	out = goAction{Name: exported(a.name), Tag: a.name, Sites: s.sites}
	if a.paths != nil {
		out.Doc = a.paths[0].taken.def.Doc
	}
	args := slices.Concat(s.params, s.picks)
	fields := make([]field, len(args))
	for i, pk := range args {
		fields[i] = field{pk.name, pk.typ}
	}
	converted, err := types.structFields(fields, out.Name)
	if err != nil {
		return out, nil, fmt.Errorf("%s: action %s: %w", src.at(a.def), a.name, err)
	}
	for i, f := range converted {
		if args[i].optional {
			f.Type = "*" + f.Type
			f.Tag += ",optional"
		}
		out.Params = append(out.Params, goParam{f, param(args[i].name), args[i].optional})
	}

	shared := sharedTypes(out.Params)
	// The method of an action with parameters has the parameters of the
	// action, so there the author has to tell them apart with aliases.
	if s.canNeedStruct() {
		if len(shared) > 0 {
			out.Struct = picksName(s)
		} else {
			delete(types.taken, picksName(s))
		}
	}
	for _, pair := range shared {
		note := fmt.Sprintf("action %s: %s", a.name, pair)
		if out.Struct != "" {
			note += "; the driver gets them as fields of " + out.Struct
		} else {
			note += ", so a driver that swaps them compiles; if they are int, str or bool, give each a type alias"
		}
		notes = append(notes, note)
	}
	return out, notes, nil
}

// render writes the declarations and what the runtime has to know into the
// template.
func render(cfg Config, src *sources, found traceContents, decls declarations) ([]byte, error) {
	sources, err := src.hashes()
	if err != nil {
		return nil, err
	}
	outDir, err := filepath.Abs(filepath.Dir(cfg.Out))
	if err != nil {
		return nil, err
	}
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	root, err := filepath.Rel(outDir, wd)
	if err != nil {
		return nil, err
	}
	cfg.ActionVar = found.actionVar // as the runtime has to look it up
	var out bytes.Buffer
	if err := tmpl.Execute(&out, map[string]any{
		"Config":       cfg,
		"Quint":        cfg.Quint,
		"Root":         filepath.ToSlash(root),
		"Sources":      sources,
		"Checked":      varNames(found.vars),
		"Skipped":      found.skipped,
		"Observations": found.observations,
		"State":        decls.state,
		"Types":        decls.types,
		"HasSums":      slices.ContainsFunc(decls.types, func(d goDecl) bool { return d.Kind == "sum" }),
		"Actions":      decls.actions,
	}); err != nil {
		return nil, err
	}
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("generated invalid Go: %w\n%s", err, out.Bytes())
	}
	return formatted, nil
}

// methodNames rejects actions that cannot each have a Driver method.
func methodNames(src *sources, actions []action) error {
	var problems []error
	owners := map[string]action{}
	for _, a := range actions {
		name := exported(a.name)
		if !token.IsIdentifier(name) {
			problems = append(problems, fmt.Errorf("%s: action %s has no Go counterpart; rename it", src.at(a.def), a.name))
			continue
		}
		if other, clash := owners[name]; clash {
			problems = append(problems, fmt.Errorf("%s and %s: actions %s and %s both need the Driver method %s; rename one of them",
				src.at(other.def), src.at(a.def), other.name, a.name, name))
			continue
		}
		owners[name] = a
	}
	return errors.Join(problems...)
}

// declaredNames rejects actions whose method has the name of a declaration of
// the generated file. Go forbids only a second State, but one name for two things
// misleads the reader.
func declaredNames(src *sources, actions []action, declared map[string]bool) error {
	var problems []error
	for _, a := range actions {
		if name := exported(a.name); declared[name] {
			problems = append(problems, fmt.Errorf("%s: action %s needs the Driver method %s, but the generated file already declares %s; rename the action",
				src.at(a.def), a.name, name, name))
		}
	}
	return errors.Join(problems...)
}

func picksName(a signature) string { return exported(a.name) + "Picks" }

// canNeedStruct says whether build reserves picksName. Only then may actionDecl
// use or free that name: otherwise a type of the spec can have it.
func (s signature) canNeedStruct() bool { return s.params == nil && len(s.picks) > 1 }

// sharedTypes describes the pairs of parameters with the same Go type, which the
// compiler cannot tell apart by position.
func sharedTypes(params []goParam) []string {
	var pairs []string
	for i, p := range params {
		for _, q := range params[i+1:] {
			if p.Type == q.Type {
				pairs = append(pairs, fmt.Sprintf("%s and %s are both %s", p.Param, q.Param, p.Type))
			}
		}
	}
	return pairs
}

// skipVars removes the named variables from vars and returns their names in
// traces. Traces lack the unused variables anyway, so skipping those is harmless.
func skipVars(vars *[]stateVar, names, unused []string) ([]string, error) {
	valid := varNames(*vars)
	skip := map[string]bool{}
	for _, name := range names {
		if i := findVar(*vars, name); i >= 0 {
			skip[(*vars)[i].name] = true
		} else if !slices.Contains(unused, name) {
			return nil, fmt.Errorf("-skip: %q is not a state variable that can be skipped; valid names: %s", name, strings.Join(valid, ", "))
		}
	}
	*vars = slices.DeleteFunc(*vars, func(v stateVar) bool { return skip[v.name] })
	if len(*vars) == 0 {
		return nil, errors.New("-skip leaves no state variable to check")
	}
	return slices.DeleteFunc(valid, func(name string) bool { return !skip[name] }), nil
}

// traceRoots returns the definitions from which quint makes traces. A spec that
// records its own actions may have only `run` definitions, for RunTest.
func traceRoots(p *ir, main *module, cfg Config) ([]*decl, error) {
	var roots []*decl
	for _, name := range []string{cmp.Or(cfg.Init, "init"), cmp.Or(cfg.Step, "step")} {
		def, err := p.root(main, name)
		if err == nil {
			roots = append(roots, def)
		} else if cfg.ActionVar == "" {
			return nil, err
		}
	}
	if cfg.ActionVar != "" {
		for _, d := range main.Declarations {
			if d.Kind == "def" && d.Qualifier == "run" {
				roots = append(roots, d)
			}
		}
	}
	return roots, nil
}

func varNames(vars []stateVar) []string {
	names := make([]string, len(vars))
	for i, v := range vars {
		names[i] = v.name
	}
	return names
}

// recordedActions reads the actions off the sum type that the spec stores its
// last action in: variants are actions, and their record fields are picks.
func recordedActions(p *ir, src *sources, actionVar *decl) ([]action, error) {
	t, err := p.resolve(actionVar.TypeAnnotation)
	if err != nil {
		return nil, err
	}
	if t.Kind != "sum" {
		return nil, fmt.Errorf("the action variable must have a sum type, not %s", t.Kind)
	}
	variants, err := t.fields()
	if err != nil {
		return nil, err
	}
	var problems []error
	actions := make([]action, len(variants))
	for i, v := range variants {
		actions[i] = action{name: v.name, def: actionVar.ID}
		if def := p.constructor(actionVar.TypeAnnotation, v.name); def != nil {
			actions[i].def = def.ID
		}
		if p.isUnit(v.typ) {
			continue
		}
		payload, err := p.resolve(v.typ)
		if err != nil {
			return nil, err
		}
		if payload.Kind != "rec" {
			actions[i].picks = []pick{{name: "value", typ: v.typ}}
			continue
		}
		fields, err := payload.fields()
		if err != nil {
			return nil, err
		}
		for _, f := range fields {
			actions[i].picks = append(actions[i].picks, pick{name: f.name, typ: f.typ})
		}
		// The runtime reads the payload before it knows the type.
		if len(fields) == 2 && slices.ContainsFunc(fields, func(f field) bool { return f.name == "tag" }) &&
			slices.ContainsFunc(fields, func(f field) bool { return f.name == "value" }) {
			problems = append(problems, fmt.Errorf("%s: the fields of variant %s are tag and value, and traces write such a record like a variant of a sum type, "+
				"so a replay could not read the arguments of the action.\n  Rename one of the two fields", src.at(actions[i].def), v.name))
		}
	}
	return actions, errors.Join(problems...)
}
