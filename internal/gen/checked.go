package gen

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// skippedReads rejects invariants and observations that read a skipped variable.
// Quint evaluates both on the state of the spec. They say something about the
// implementation only because the replay finds its state equal to that state.
func skippedReads(p *ir, src *sources, main *module, skipped []string) error {
	var problems []error
	for _, d := range slices.Concat(p.declared(main, "invariant", false), p.declared(main, "observation", false)) {
		reads, err := stateVars(p, src, main, []*decl{d})
		if err != nil {
			problems = append(problems, err)
			continue
		}
		reads = slices.DeleteFunc(reads, func(v stateVar) bool { return !slices.Contains(skipped, v.name) })
		if len(reads) > 0 {
			names := strings.Join(varNames(reads), ", ")
			problems = append(problems, fmt.Errorf("%s: %s %s reads %s, which -skip leaves out of State, so the test would not hold the implementation to it.\n"+
				"  Take %s out of -skip, or remove or rewrite the %s", src.at(d.ID), d.Qualifier, d.Name, names, names, d.Qualifier))
		}
	}
	return errors.Join(problems...)
}

// unassignedVars rejects definitions that leave a checked variable without a
// value. Quint accepts them, and leaves the variable out of the states that they
// make.
//
// Quint itself checks that all branches of a definition assign the same variables,
// so one assignment for each root is enough. That check does not see everything,
// and neither does this one: see TestUnassignedVariableAtRunTime.
func unassignedVars(p *ir, src *sources, main *module, roots []*decl, vars []stateVar) error {
	var problems []error
	for _, root := range roots {
		reached, err := stateVars(p, src, main, []*decl{root})
		if err != nil {
			return err
		}
		reached = slices.DeleteFunc(reached, func(v stateVar) bool { return !v.assigned })
		if root.Qualifier == "run" && len(reached) == 0 {
			continue // it makes no states
		}
		var missing []string
		for _, v := range vars {
			if findVar(reached, v.name) < 0 {
				missing = append(missing, v.short)
			}
		}
		if len(missing) > 0 {
			names := strings.Join(missing, ", ")
			problems = append(problems, fmt.Errorf("%[1]s: %[2]s never assigns %[3]s, so in traces the states after %[2]s have no value for %[3]s, and the test would have nothing to compare.\n"+
				"  Assign %[3]s in init and in every action, also where the value stays the same", src.at(root.ID), root.Name, names))
		}
	}
	return errors.Join(problems...)
}
