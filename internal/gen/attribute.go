package gen

import (
	"errors"
	"fmt"
)

// unattributedChanges rejects steps whose changes a trace does not attribute to
// one action. It makes this true of every action that gets a method: the state
// before the step, the arguments and the picks of the method determine the state
// after it. For that,
//
//   - the recorded action makes all changes of the step;
//   - it is declared in a module, so it cannot use values from around the call;
//   - the root is not recorded in place of the actions between which it chooses.
//
// Picks made outside of the recorded action can then only decide whether the step
// happens, unless they are arguments.
func unattributedChanges(p *ir, src *sources, actions []action) error {
	var problems []error
	reported := map[int]bool{}
	report := func(id int, format string, args ...any) {
		if !reported[id] {
			reported[id] = true
			problems = append(problems, fmt.Errorf("%s: %s", src.at(id), fmt.Sprintf(format, args...)))
		}
	}
	for _, a := range actions {
		for _, o := range a.paths {
			t := o.taken
			if p.home(t.def) == nil {
				report(t.def.ID, "action %s is defined inside another definition, so it can use values that its driver method does not receive.\n"+
					"  Define it in the module, and pass it those values as parameters", a.name)
			}
			if c := o.nested; c != nil {
				reportRoot(report, src, t.name, c)
			}
			if o.outside != nil {
				reportOutside(report, t, o)
			}
		}
	}
	return errors.Join(problems...)
}

func reportRoot(report func(int, string, ...any), src *sources, name string, c *change) {
	if c.choice != 0 {
		report(c.choice, "%[1]s chooses here without `any`, so traces record the name %[1]s for every alternative, and the driver could not tell them apart.\n"+
			"  Make each alternative a named action that contains its own condition, and list them: action %[1]s = any { first, second }", name)
		return
	}
	lost := c.calls[1]
	report(lost.at, "%[1]s calls action %[2]s without `any`, so traces record the name %[1]s, and the driver would get no method for %[2]s.\n"+
		"  Put the call, with its picks, into a branch: action %[1]s = any { %[3]s }", name, lost.def.Name, src.text(lost.at))
}

func reportOutside(report func(int, string, ...any), t taken, o outcome) {
	c := o.outside
	at, what := c.id, "the assignment to "+c.variable
	// The first call that led to the change but not to the recorded action.
	for i, other := range c.calls {
		if i >= len(t.calls) || t.calls[i] != other {
			at, what = other.at, "action "+other.def.Name
			break
		}
	}
	if o.inside == nil {
		report(at, "traces call this step %[1]s, which changes nothing, and do not mention %[2]s.\n"+
			"  Declare %[1]s with `val` or `def`, so that it does not give the step its name", t.name, what)
		return
	}
	report(at, "traces call this step %[1]s, but %[2]s changes the state outside of action %[1]s, so the driver would not hear of it.\n"+
		"  Let the branch call one named action that makes all changes of the step, and pass it the picks that they use", t.name, what)
}
