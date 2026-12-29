package gen

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// observationNames returns the observations that a run has to look for. The
// variables are those of traces.
func observationNames(p *ir, src *sources, main *module, vars []stateVar) ([]string, error) {
	var names []string
	var problems []error
	for _, o := range p.declared(main, "observation", false) {
		if strings.Contains(o.Name, "::") {
			problems = append(problems, fmt.Errorf("%s: quint does not look for observation %s, because its name contains `::`; rename it",
				src.at(o.ID), o.Name))
			continue
		}
		names = append(names, o.Name)
		reads, err := stateVars(p, src, main, []*decl{o})
		if err != nil {
			problems = append(problems, err)
			continue
		}
		for _, v := range reads {
			if !slices.ContainsFunc(vars, func(set stateVar) bool { return set.name == v.name }) {
				problems = append(problems, fmt.Errorf("%s: observation %s reads variable %s, which no action sets, so quint cannot evaluate it; "+
					"set the variable in an action that `init` or `step` calls, or leave it out of the observation", src.at(o.ID), o.Name, v.name))
			}
		}
	}
	return names, errors.Join(problems...)
}

// leftOutObservations returns a note about each observation of the spec that
// quint does not look for: main has no bare name for it, and no observation of
// main refers to it.
func leftOutObservations(p *ir, src *sources, main *module) []string {
	declared := p.declared(main, "observation", false)
	referred := referredObservations(p, declared)
	seen := map[int]bool{}
	for _, o := range declared {
		seen[o.ID] = true
	}

	var notes []string
	leftOut := func(name string, o *decl) {
		seen[o.ID] = true
		notes = append(notes, fmt.Sprintf("%s: a run does not look for observation %s, because module %s does not import it under its bare name; "+
			"to look for it, declare an observation in module %s that refers to it", src.at(o.ID), name, main.Name, main.Name))
	}
	for _, d := range main.Declarations {
		from := p.source(main, d)
		if from == nil || d.qualifier() == "" {
			continue
		}
		for _, o := range p.declared(from, "observation", true) {
			// The observation of another instance is another observation.
			if referred[observationUse{o.ID, d.ID}] {
				seen[o.ID] = true
			} else if d.Kind == "instance" || !seen[o.ID] {
				leftOut(d.qualifier()+"::"+o.Name, o)
			}
		}
	}
	for _, m := range p.closure(main.Name) {
		for _, d := range m.Declarations {
			if d.isObservation() && !seen[d.ID] {
				leftOut(d.Name, d)
			}
		}
	}
	return notes
}

// observationUse is an observation and the import that it came through, as ids.
type observationUse struct{ def, through int }

// referredObservations returns the imported observations that the given ones use.
func referredObservations(p *ir, observations []*decl) map[observationUse]bool {
	referred := map[observationUse]bool{}
	for _, o := range observations {
		p.eachUse(o.Expr, func(def *decl) {
			if def.isObservation() && def.ImportedFrom != nil {
				referred[observationUse{def.ID, def.ImportedFrom.ID}] = true
			}
		})
	}
	return referred
}

// eachUse calls f with the definition of each name that e uses directly.
func (p *ir) eachUse(e *expr, f func(*decl)) {
	if e == nil {
		return
	}
	if def := p.lookup(e.ID); def != nil {
		f(def)
	}
	for _, arg := range e.Args {
		p.eachUse(arg, f)
	}
	if e.Opdef != nil {
		p.eachUse(e.Opdef.Expr, f)
	}
	p.eachUse(e.Expr, f)
}

// declared lists the definitions with that qualifier, `observation` or
// `invariant`, that quint finds in m: its own, and those that m imports or exports
// under their bare name. If exported is set, it lists what a module that imports m
// gets, since quint does not pass imports on.
func (p *ir) declared(m *module, qualifier string, exported bool) []*decl {
	var found []*decl
	for _, d := range m.Declarations {
		if d.Kind == "def" && d.Qualifier == qualifier {
			found = append(found, d)
			continue
		}
		from := p.source(m, d)
		if from == nil || d.qualifier() != "" || exported && d.Kind != "export" {
			continue
		}
		for _, o := range p.declared(from, qualifier, true) {
			if d.DefName != "" && d.DefName != "*" && d.DefName != o.Name {
				continue
			}
			imported := *o
			imported.ImportedFrom, imported.Namespaces = d, nil
			if d.Kind == "instance" {
				imported.Namespaces = []string{d.ProtoName, m.Name}
			}
			// Of two ways to one definition, quint keeps the last.
			found = slices.DeleteFunc(found, func(f *decl) bool { return f.ID == o.ID })
			found = append(found, &imported)
		}
	}
	return found
}

func (d *decl) isObservation() bool { return d.Kind == "def" && d.Qualifier == "observation" }

// qualifier is what an import, instance or export puts before the names that it
// brings in. This is quint's own rule.
func (d *decl) qualifier() string {
	switch {
	case d.Kind == "instance":
		return d.QualifiedName
	case d.DefName != "":
		return ""
	default:
		return cmp.Or(d.QualifiedName, d.ProtoName)
	}
}

// source returns the module that an import, instance or export of m takes its
// definitions from. An export can name it by the qualifier of an import.
func (p *ir) source(m *module, d *decl) *module {
	switch d.Kind {
	case "import", "instance":
		return p.module(d.ProtoName)
	case "export":
		for _, from := range m.Declarations {
			if (from.Kind == "import" || from.Kind == "instance") && from.QualifiedName == d.ProtoName {
				return p.module(from.ProtoName)
			}
		}
		return p.module(d.ProtoName)
	}
	return nil
}
