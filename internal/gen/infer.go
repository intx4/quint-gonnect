package gen

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// action is a spec action as it shows up in traces.
type action struct {
	name  string
	def   int       // id of its definition, for error messages
	paths []outcome // empty if the spec records its own actions, with these picks
	picks []pick
}

type pick struct {
	name     string
	typ      *typ
	optional bool // only some of the paths through the action make this pick
	def      int  // id of the nondet binding
}

// outcome is one path through init or step: what quint would report as
// mbt::actionTaken and mbt::nondetPicks if it took that path.
type outcome struct {
	taken  taken
	picks  []pick
	within string // innermost definition entered, for error messages
	branch int    // id of the innermost branch of `any` chosen, if any

	// The first change of the state on this path that the call in taken makes,
	// and the first one that anything else makes. See unattributedChanges.
	inside, outside *change
	// If the root definition itself names the step: the first change that has
	// another action or a choice between it and the root.
	nested *change
}

// change is an assignment to a state variable.
type change struct {
	id       int
	variable string
	calls    []call // that led to it, outermost first
	choice   int    // id of an `if` or `match` that the root definition itself makes, if one leads here
}

// call is a use of a named action.
type call struct {
	def *decl
	at  int // id of the calling expression
}

// taken is the call that gave a step its action name.
type taken struct {
	name string
	def  *decl
	args []operand // nil until the action is called, if it was passed as an operator
	from int       // number of picks made before the call
	at   int       // id of the calling expression
	scope
	calls []call // that led to it, and the call itself
	open  bool   // the walker is still inside of the call
}

func (t taken) hasParams() bool {
	return t.def.Expr.Kind == "lambda" && len(t.def.Expr.Params) > 0
}

func (w *walker) key(o outcome) string {
	names := make([]string, len(o.picks))
	for i, p := range o.picks {
		names[i] = fmt.Sprintf("%s:%s@%d", p.name, w.ir.shape(p.typ), p.def)
	}
	args := make([]int, len(o.taken.args))
	for i, a := range o.taken.args {
		args[i] = a.expr.ID
		if def := w.ir.nondet(a.expr); def != nil {
			args[i] = def.ID
		}
	}
	def := 0
	if o.taken.def != nil {
		def = o.taken.def.ID
	}
	outside, nested := 0, 0
	if o.outside != nil {
		outside = o.outside.id
	}
	if o.nested != nil {
		nested = o.nested.id
	}
	return fmt.Sprintf("%s@%d%v%v %d %s %v %d %d", o.taken.name, def, o.taken.instances, args, o.taken.from, strings.Join(names, ","),
		o.inside != nil, outside, nested)
}

// walker enumerates outcomes by following quint's own bookkeeping:
//   - the first named action entered becomes the action taken;
//   - `any` forgets that name, so the innermost chosen branch wins;
//   - picks add up along the path, and `any` does not forget them;
//   - arguments are evaluated before the action they are passed to.
//
// It does not evaluate conditions, so it can report paths that never happen. The
// one exception is a branch that is literally `false`, the idiom for "disabled".
type walker struct {
	ir     *ir
	src    *sources
	scope  scope
	calls  []call
	choice int
	err    error

	problems []error
	reported map[int]bool // expressions with a problem
	valued   map[int]bool // definitions that value has read
}

func (w *walker) report(id int, format string, args ...any) {
	if !w.reported[id] {
		w.reported[id] = true
		w.problems = append(w.problems, fmt.Errorf("%s: %s", w.src.at(id), fmt.Sprintf(format, args...)))
	}
}

// value reads an expression that is evaluated for its value. A pick or a named
// action in it would show up in traces, but only if quint gets to evaluate it.
func (w *walker) value(e *expr) {
	if e == nil {
		return
	}
	if e.Opcode == "assign" {
		w.reportAction(e, w.src.text(e.ID))
		return
	}
	if def := w.ir.lookup(e.ID); def != nil && (e.Kind == "name" || e.Kind == "app") {
		switch {
		case def.Kind == "param":
			if op, ok := w.scope.args[def.ID]; ok {
				outer := w.scope
				w.scope = op.in
				w.value(op.expr)
				w.scope = outer
			}
		case def.Kind != "def":
		case def.Qualifier == "action" || def.Qualifier == "run":
			w.reportAction(e, "action "+def.Name)
			return
		case def.Qualifier != "nondet" && !w.valued[def.ID]:
			w.valued[def.ID] = true
			w.value(def.Expr)
		}
	}
	for _, arg := range e.Args {
		w.value(arg)
	}
	if e.Opdef != nil && e.Opdef.Qualifier == "nondet" {
		w.report(e.Opdef.ID, "the nondet pick %[1]s is made inside a condition or a value, where gonnect-gen cannot tell which steps make it.\n"+
			"  Bind %[1]s in the action itself, before the expression that uses it", e.Opdef.Name)
	}
	if e.Opdef != nil && e.Opdef.Qualifier != "action" {
		w.value(e.Opdef.Expr)
	}
	w.value(e.Expr)
}

func (w *walker) reportAction(e *expr, what string) {
	w.report(e.ID, "%s is used inside a condition or a value, where gonnect-gen cannot tell which steps run it.\n"+
		"  If it only checks something, declare it with `val` or `def`; if it changes the state, declare the operator around it with `action`", what)
}

// walkArgs walks operands. Literals are skipped because `false` as an operand
// is a value, whereas `false` as an action disables the path.
func (w *walker) walkArgs(es []*expr, in []outcome) []outcome {
	for _, e := range es {
		if e.Kind == "name" || e.Kind == "app" || e.Kind == "let" {
			in = w.walk(e, in)
		}
	}
	return in
}

func (w *walker) walk(e *expr, in []outcome) []outcome {
	if w.err != nil {
		return in
	}
	switch e.Kind {
	case "name":
		if def := w.ir.lookup(e.ID); def != nil && def.Qualifier == "action" {
			return w.enter(def, nil, e.ID, in)
		} else if def != nil && def.Qualifier == "run" {
			w.reportRun(e, def)
		} else if def == nil || def.Kind != "param" { // the caller walked its argument
			w.value(e)
		}
		return in

	case "let":
		if e.Opdef.Qualifier != "action" {
			w.value(e.Opdef.Expr)
		}
		if e.Opdef.Qualifier == "nondet" {
			t := e.Opdef.TypeAnnotation
			if t == nil {
				t = w.ir.typeOf(e.Opdef.ID)
			}
			if t == nil {
				w.err = fmt.Errorf("quint gave no type for nondet %s", e.Opdef.Name)
				return in
			}
			in = eachOutcome(in, func(o outcome) outcome {
				o.picks = append(slices.Clip(o.picks), pick{name: e.Opdef.Name, typ: t, def: e.Opdef.ID})
				return o
			})
		}
		return w.walk(e.Expr, in)

	case "app":
		return w.walkApp(e, in)

	case "bool":
		if e.Value == false {
			return nil
		}
		return in

	default: // other literals, and lambdas, which only matter once applied
		return in
	}
}

func (w *walker) walkApp(e *expr, in []outcome) []outcome {
	if def := w.ir.lookup(e.ID); def != nil {
		switch {
		case def.Kind == "param":
			in = w.walkArgs(e.Args, in)
			return w.apply(w.scope.args[def.ID], w.bound(e.Args), e.ID, in)
		case def.Qualifier == "action":
			in = w.walkArgs(e.Args, in)
			return w.enter(def, w.bound(e.Args), e.ID, in)
		case def.Qualifier == "run":
			w.reportRun(e, def)
		default:
			w.value(e)
		}
		return in
	}

	switch e.Opcode {
	case "actionAny":
		var out []outcome
		for _, arg := range e.Args {
			out = append(out, w.walk(arg, eachOutcome(in, func(o outcome) outcome {
				if o.outside == nil {
					o.outside = o.inside
				}
				o.taken, o.inside, o.nested, o.branch = taken{}, nil, nil, arg.ID
				return o
			}))...)
		}
		return w.dedupe(out)

	case "ite":
		w.value(e.Args[0])
		defer w.choose(e)()
		return w.dedupe(slices.Concat(w.walk(e.Args[1], in), w.walk(e.Args[2], in)))

	case "matchVariant": // scrutinee, then label and lambda pairs
		w.value(e.Args[0])
		defer w.choose(e)()
		var out []outcome
		for i := 2; i < len(e.Args); i += 2 {
			out = append(out, w.apply(operand{e.Args[i], w.scope}, nil, e.ID, in)...)
		}
		return w.dedupe(out)

	case "assign":
		w.value(e.Args[1])
		c := &change{e.ID, e.Args[0].Name, w.calls, w.choice}
		return eachOutcome(in, func(o outcome) outcome {
			if o.taken.open && o.inside == nil {
				o.inside = c
			}
			if !o.taken.open && o.outside == nil {
				o.outside = c
			}
			if o.nested == nil && len(o.taken.calls) == 1 && (len(c.calls) > 1 || c.choice != 0) {
				o.nested = c
			}
			return o
		})

	case "actionAll":
		for _, arg := range e.Args {
			in = w.walk(arg, in)
		}
		return in

	case "then", "expect", "reps", "fail":
		w.report(e.ID, "`%s` belongs in a `run`: a branch of `any` has to make exactly one step, with one action.\n"+
			"  Give each action a branch of its own, and test the sequence in a `run` definition", e.Opcode)
		return in

	default:
		for _, arg := range e.Args {
			w.value(arg)
		}
		return in
	}
}

func (w *walker) reportRun(e *expr, def *decl) {
	w.report(e.ID, "%s is a `run`, which makes steps of its own; a branch of `any` has to make exactly one step, with one action.\n"+
		"  Call an action instead", def.Name)
}

// choose notes that the walk goes through a choice of the root definition. It
// returns the function that ends it.
func (w *walker) choose(e *expr) func() {
	outer := w.choice
	if outer == 0 && len(w.calls) == 1 {
		w.choice = e.ID
	}
	return func() { w.choice = outer }
}

// enter records a call of a named action and walks its body.
func (w *walker) enter(def *decl, args []operand, at int, in []outcome) []outcome {
	outer, outerCalls := w.scope, w.calls
	defer func() { w.scope, w.calls = outer, outerCalls }()
	w.scope = w.scope.enter(def, at)
	w.calls = append(slices.Clip(w.calls), call{def, at})
	passed := def.Expr.Kind == "lambda" && args == nil // as an operator, not called yet
	in = eachOutcome(in, func(o outcome) outcome {
		if o.taken.name == "" {
			o.taken = taken{def.Name, def, args, len(o.picks), at, w.scope, w.calls, !passed}
		} else if o.taken.def == def && o.taken.hasParams() && o.taken.args == nil {
			o.taken.args, o.taken.from, o.taken.calls, o.taken.open = args, len(o.picks), w.calls, !passed
		}
		o.within = def.Name
		return o
	})
	if passed {
		return in
	}
	if def.Expr.Kind != "lambda" {
		in = w.walk(def.Expr, in)
	} else {
		in = w.apply(operand{def.Expr, w.scope}, args, at, in)
	}
	return eachOutcome(in, func(o outcome) outcome {
		if len(o.taken.calls) == len(w.calls) {
			o.taken.open = false
		}
		return o
	})
}

// apply walks the body of an operator value: a lambda or a name for one.
func (w *walker) apply(op operand, args []operand, at int, in []outcome) []outcome {
	if op.expr == nil {
		return in
	}
	outer := w.scope
	defer func() { w.scope = outer }()
	w.scope = op.in
	switch op.expr.Kind {
	case "name":
		def := w.ir.lookup(op.expr.ID)
		switch {
		case def == nil:
			return in
		case def.Kind == "param":
			return w.apply(w.scope.args[def.ID], args, at, in)
		case def.Qualifier == "action":
			return w.enter(def, args, at, in)
		}
		return in
	case "lambda":
		w.scope = w.scope.bind(op.expr, args)
		return w.walk(op.expr.Expr, in)
	}
	return in
}

// bound pairs the arguments of a call with the scope of the call, and replaces
// parameters by what the caller passed for them.
func (w *walker) bound(args []*expr) []operand {
	out := make([]operand, len(args))
	for i, arg := range args {
		out[i] = operand{arg, w.scope}
		if def := w.ir.lookup(arg.ID); arg.Kind == "name" && def != nil {
			if passed, ok := w.scope.args[def.ID]; ok {
				out[i] = passed
			}
		}
	}
	return out
}

func eachOutcome(in []outcome, f func(outcome) outcome) []outcome {
	out := make([]outcome, len(in))
	for i, o := range in {
		out[i] = f(o)
	}
	return out
}

func (w *walker) dedupe(in []outcome) []outcome {
	seen := map[string]bool{}
	var out []outcome
	for _, o := range in {
		if !seen[w.key(o)] {
			seen[w.key(o)] = true
			out = append(out, o)
		}
	}
	return out
}

// inferActions lists the actions a trace of init and step can contain.
func inferActions(p *ir, src *sources, main *module, initName, stepName string) ([]action, error) {
	w := &walker{ir: p, src: src, reported: map[int]bool{}, valued: map[int]bool{}}
	var order []string
	paths := map[string][]outcome{}
	for _, root := range []string{initName, stepName} {
		def, err := p.root(main, root)
		if err != nil {
			return nil, err
		}
		outcomes := w.enter(def, nil, def.ID, []outcome{{}})
		if w.err != nil {
			return nil, w.err
		}
		for _, o := range outcomes {
			if o.taken.name == "" {
				w.report(o.branch, "this branch of `any` in action %s calls no named action, so its steps "+
					"would be anonymous in traces; move it to an action of its own", o.within)
				continue
			}
			if root == initName {
				o.nested = nil // whatever init calls, the driver has one method for it
			}
			name := o.taken.name
			if paths[name] == nil {
				order = append(order, name)
			}
			paths[name] = append(paths[name], o)
		}
	}

	if len(w.problems) > 0 {
		return nil, errors.Join(w.problems...)
	}

	actions := make([]action, len(order))
	for i, name := range order {
		actions[i] = action{name: name, def: paths[name][0].taken.def.ID, paths: paths[name]}
	}
	return actions, nil
}

// mergePicks makes one signature of all paths: a pick is optional unless every
// path makes it. No path makes a pick twice; see hiddenPicks.
func mergePicks(ir *ir, paths []outcome) ([]pick, error) {
	var merged []pick
	count := map[string]int{}
	for _, o := range paths {
		for _, p := range o.picks {
			i := slices.IndexFunc(merged, func(m pick) bool { return m.name == p.name })
			if i < 0 {
				merged = append(merged, p)
			} else if ir.shape(merged[i].typ) != ir.shape(p.typ) {
				return nil, fmt.Errorf("pick %s has a different type on different paths; rename one of them", p.name)
			}
			count[p.name]++
		}
	}
	for i := range merged {
		merged[i].optional = count[merged[i].name] < len(paths)
	}
	return merged, nil
}
