package gen

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// signature is what the Driver method of an action receives.
type signature struct {
	name   string
	params []pick // the action's parameters; never optional
	picks  []pick // made by the action itself
	sites  []site // empty if the action has no parameters
}

// site is one combination of picks with which a step can call an action.
// Quint records picks, not arguments, so the picks have to tell which call it was.
type site struct {
	Picks []string          // every pick of the step, sorted
	Args  map[string]string // method argument -> pick; other picks do not concern the action
	taken taken
}

// signatures finds out how the arguments of each action show up in traces.
func signatures(p *ir, src *sources, actions []action) ([]signature, error) {
	out := make([]signature, len(actions))
	var problems []error
	for i, a := range actions {
		var err error
		if out[i], err = signatureOf(p, src, a); err != nil {
			problems = append(problems, err)
		}
	}
	return out, errors.Join(problems...)
}

func signatureOf(p *ir, src *sources, a action) (signature, error) {
	s := signature{name: a.name, picks: a.picks}
	if a.paths == nil {
		return s, nil
	}
	own := a.paths // with only the picks that the action itself makes
	if i := slices.IndexFunc(a.paths, func(o outcome) bool { return o.taken.hasParams() }); i >= 0 {
		def := a.paths[i].taken.def
		var err error
		if s.params, err = declaredParams(p, def); err != nil {
			return s, err
		}
		sites, err := callSites(p, src, a, def, s.params)
		if err != nil {
			return s, err
		}
		if err := unrecordedArgs(p, src, a, s.params); err != nil {
			return s, err
		}
		if s.sites, err = distinctSites(src, a.name, sites); err != nil {
			return s, err
		}
		own = eachOutcome(a.paths, func(o outcome) outcome { return outcome{picks: o.picks[o.taken.from:]} })
	}
	var err error
	if s.picks, err = mergePicks(p, own); err != nil {
		return s, fmt.Errorf("action %s: %w", a.name, err)
	}
	return s, nil
}

func declaredParams(p *ir, def *decl) ([]pick, error) {
	var params []pick
	for _, param := range def.Expr.Params {
		t := param.TypeAnnotation
		if t == nil {
			t = p.typeOf(param.ID)
		}
		if t == nil {
			return nil, fmt.Errorf("quint gave no type for parameter %s of action %s", param.Name, def.Name)
		}
		params = append(params, pick{name: param.Name, typ: t, def: param.ID})
	}
	return params, nil
}

// callSites returns, for each path to the action, which pick fills which argument
// of the method. It leaves out the arguments that unrecordedArgs rejects.
func callSites(p *ir, src *sources, a action, def *decl, params []pick) ([]site, error) {
	sites := make([]site, len(a.paths))
	for i, o := range a.paths {
		if o.taken.args == nil {
			return nil, fmt.Errorf("%s: action %s is passed as an operator and never called with arguments that gonnect-gen can follow; "+
				"call it directly", src.at(def.ID), a.name)
		}
		st := site{Args: map[string]string{}, taken: o.taken}
		for _, pk := range o.picks {
			st.Picks = append(st.Picks, pk.name)
		}
		slices.Sort(st.Picks)
		for j, passed := range o.taken.args {
			if bound := p.nondet(passed.expr); bound != nil {
				st.Args[params[j].name] = bound.Name
			}
		}
		for _, pk := range o.picks[o.taken.from:] {
			if _, clash := st.Args[pk.name]; clash {
				return nil, fmt.Errorf("%s: action %s has both a parameter and a pick called %s; rename one of them", src.at(pk.def), a.name, pk.name)
			}
			st.Args[pk.name] = pk.name
		}
		sites[i] = st
	}
	return sites, nil
}

// unrecordedArgs rejects arguments that are not picks, since traces lack them.
func unrecordedArgs(p *ir, src *sources, a action, params []pick) error {
	var problems []error
	reported := map[int]bool{}
	for _, o := range a.paths {
		for j, passed := range o.taken.args {
			arg := passed.expr
			if p.nondet(arg) != nil || reported[arg.ID] {
				continue
			}
			reported[arg.ID] = true
			format := "%[1]s: action %[2]s, parameter %[3]s: %[4]s is not a nondet pick, so its value would be missing from the traces.\n" +
				"  Bind it with a nondet over a singleton set and pass that:\n" +
				"    nondet %[3]s = Set(%[4]s).oneOf()"
			if params[j].typ.Kind == "oper" || p.isAction(arg) {
				format = "%s: action %s, parameter %s: %s is an operator, not a value that a trace can record.\n" +
					"  Move this call into an action without parameters"
			}
			problems = append(problems, fmt.Errorf(format, src.at(arg.ID), a.name, params[j].name, src.text(arg.ID)))
		}
	}
	return errors.Join(problems...)
}

// distinctSites drops repeated call sites, and rejects two that make the same
// picks but use them differently.
func distinctSites(src *sources, name string, sites []site) ([]site, error) {
	var distinct []site
	for _, st := range sites {
		i := slices.IndexFunc(distinct, func(d site) bool { return slices.Equal(d.Picks, st.Picks) })
		if i < 0 {
			distinct = append(distinct, st)
			continue
		}
		if other := distinct[i]; !maps.Equal(other.Args, st.Args) {
			return nil, fmt.Errorf("%s and %s: these two calls of action %s make the same picks {%s} but use them differently, "+
				"so a trace does not tell which call a step made.\n  Rename a nondet in one of them",
				src.at(other.taken.args[0].expr.ID), src.at(st.taken.args[0].expr.ID), name, strings.Join(st.Picks, ", "))
		}
	}
	return distinct, nil
}

// openTypes rejects parameters, picks and state variables of a record type of
// which quint knows only some fields. It infers such a type for a parameter
// without an annotation, from the fields that the definition uses.
func openTypes(p *ir, src *sources, vars []stateVar, sigs []signature) error {
	var problems []error
	for _, v := range vars {
		if p.open(v.TypeAnnotation) {
			problems = append(problems, fmt.Errorf("%s: state variable %s: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.\n"+
				"  Annotate %s in module %s with a type that lists every field", src.at(v.ID), v.name, v.Name, p.home(v.decl).Name))
		}
	}
	for _, s := range sigs {
		for _, param := range s.params {
			if p.open(param.typ) {
				rest := ""
				if len(s.params) > 1 {
					rest = ", ..."
				}
				problems = append(problems, fmt.Errorf("%s: action %s, parameter %[3]s: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.\n"+
					"  Annotate %[3]s with a type that lists every field; quint then also needs the types of the other parameters and of the result:\n"+
					"    action %[2]s(%[3]s: %[4]s%[5]s): bool", src.at(param.def), s.name, param.name, exported(param.name), rest))
			}
		}
		for _, pk := range s.picks {
			if p.open(pk.typ) {
				problems = append(problems, fmt.Errorf("%s: action %s, pick %[3]s: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.\n"+
					"  Annotate %[3]s with a type that lists every field:\n"+
					"    nondet %[3]s: %[4]s = <the set>", src.at(pk.def), s.name, pk.name, exported(pk.name)))
			}
		}
	}
	return errors.Join(problems...)
}

// nondet returns the binding that e names, or nil if e is anything else.
func (p *ir) nondet(e *expr) *decl {
	if e.Kind != "name" {
		return nil
	}
	if def := p.lookup(e.ID); def != nil && def.Qualifier == "nondet" {
		return def
	}
	return nil
}

func (p *ir) isAction(e *expr) bool {
	switch e.Opcode {
	case "assign", "actionAll", "actionAny":
		return true
	}
	def := p.lookup(e.ID)
	return e.Kind != "let" && def != nil && def.Qualifier == "action"
}

// hiddenPicks rejects steps that make two picks of one name. Quint records one
// value per name, so the other would be missing from the traces.
func hiddenPicks(src *sources, actions []action) error {
	var problems []error
	reported := map[[2]int]bool{}
	for _, a := range actions {
		for _, o := range a.paths {
			made := map[string]int{}
			for _, pk := range o.picks {
				first, again := made[pk.name]
				if !again {
					made[pk.name] = pk.def
					continue
				}
				pair := [2]int{first, pk.def}
				if reported[pair] {
					continue
				}
				reported[pair] = true
				if first == pk.def {
					problems = append(problems, fmt.Errorf("%s: one step can make the nondet pick %s twice, and quint records only one of the values.\n"+
						"  Give each use a nondet binding with a name of its own", src.at(pk.def), pk.name))
					continue
				}
				problems = append(problems, fmt.Errorf("%s and %s: one step can make both of these nondet picks called %s, and quint records only one of them.\n"+
					"  Rename one of the two bindings", src.at(first), src.at(pk.def), pk.name))
			}
		}
	}
	return errors.Join(problems...)
}
