package gen

import (
	"errors"
	"fmt"
	"slices"
)

// recordsEveryStep rejects definitions that can leave the action variable as it
// was. The step would then look like another step of the previous action. It
// accepts only assignments whose value it can follow to a variant.
//
// Quint itself checks that all actions of a step or a run assign the same
// variables, so one assignment for each root is enough.
func recordsEveryStep(p *ir, src *sources, roots []*decl, actionVar stateVar) error {
	r := &recorder{ir: p, src: src, actionVar: actionVar, seen: map[string]bool{}, params: map[int][]int{}, reported: map[int]bool{}}
	for _, root := range roots {
		r.assigned, r.changed = false, false
		clear(r.seen)
		r.call(root, nil, root.ID, scope{})
		if r.changed && !r.assigned {
			r.report(root.ID, "%s never assigns %s, so its traces do not say which action it took.\n"+
				"  Assign %s in every action", root.Name, actionVar.short, actionVar.short)
		}
	}
	return errors.Join(r.problems...)
}

type recorder struct {
	ir                *ir
	src               *sources
	actionVar         stateVar
	seen              map[string]bool // calls visited, by key
	params            map[int][]int   // what paramsOf found, by expression id
	assigned, changed bool
	problems          []error
	reported          map[int]bool
}

func (r *recorder) report(id int, format string, args ...any) {
	if !r.reported[id] {
		r.reported[id] = true
		r.problems = append(r.problems, fmt.Errorf("%s: %s", r.src.at(id), fmt.Sprintf(format, args...)))
	}
}

// call visits the body of def. Args is nil if they are unknown.
func (r *recorder) call(def *decl, args []operand, at int, s scope) {
	if def.Kind != "def" || def.Qualifier == "nondet" {
		return
	}
	s = s.enter(def, at)
	if def.Expr.Kind == "lambda" {
		s = s.bind(def.Expr, args)
	}
	key := r.key(operand{def.Expr, s})
	if r.seen[key] {
		return
	}
	r.seen[key] = true
	r.apply(operand{def.Expr, s}, nil) // s has the arguments
}

// key identifies all that a visit of op depends on: the expression, the instance,
// and what the parameters that it can reach stand for, down to the first caller.
func (r *recorder) key(op operand) string {
	key := fmt.Sprint(op.expr.ID, op.in.namespaces, op.in.instances)
	for _, id := range r.paramsOf(op.expr) {
		if passed, ok := op.in.args[id]; ok {
			key += fmt.Sprintf(" %d=(%s)", id, r.key(passed))
		}
	}
	return key
}

// paramsOf lists the parameters that e uses, directly or through definitions.
func (r *recorder) paramsOf(e *expr) []int {
	if known, ok := r.params[e.ID]; ok {
		return known
	}
	var ids []int
	r.ir.eachUse(e, func(def *decl) {
		if def.Kind == "param" {
			ids = append(ids, def.ID)
		} else if def.Expr != nil {
			ids = append(ids, r.paramsOf(def.Expr)...)
		}
	})
	slices.Sort(ids)
	r.params[e.ID] = slices.Compact(ids)
	return r.params[e.ID]
}

func (r *recorder) apply(op operand, args []operand) {
	if op.expr == nil {
		return
	}
	if op.expr.Kind == "lambda" {
		r.visit(op.expr.Expr, op.in.bind(op.expr, args))
		return
	}
	r.visit(op.expr, op.in)
}

func (r *recorder) visit(e *expr, s scope) {
	if e == nil {
		return
	}
	if e.Opcode == "assign" {
		r.changed = true
		target := r.ir.lookup(e.Args[0].ID)
		if target != nil && target.ID == r.actionVar.ID && s.enter(target, e.Args[0].ID).traceName(target.Name) == r.actionVar.name {
			r.assigned = true
			if !r.variant(e.Args[1], s) {
				r.report(e.ID, "%s does not name the action of this step: gonnect-gen cannot follow the value to a variant of %s, "+
					"and if it is an old one, the replay repeats an earlier action.\n"+
					"  Assign the variant that stands for the action, with the arguments of the action", r.src.text(e.ID), typeName(r.actionVar.TypeAnnotation))
			}
		}
		return
	}
	def := r.ir.lookup(e.ID)
	if e.Kind != "name" && e.Kind != "app" {
		def = nil
	}
	if def != nil {
		if def.Kind == "param" {
			if op, ok := s.args[def.ID]; ok {
				r.applyNamed(op, r.bound(e.Args, s))
			}
		} else {
			r.call(def, r.bound(e.Args, s), e.ID, s)
		}
	}
	for _, arg := range e.Args {
		// An operator passed to a definition is visited where that applies it.
		if def == nil || !r.operator(arg) {
			r.visit(arg, s)
		}
	}
	r.visit(e.Expr, s) // of a let or a lambda; a let's definition is visited where it is used
}

func (r *recorder) operator(e *expr) bool {
	if e.Kind == "lambda" {
		return true
	}
	def := r.ir.lookup(e.ID)
	return e.Kind == "name" && def != nil && (def.Kind == "param" || def.Expr != nil && def.Expr.Kind == "lambda")
}

// applyNamed applies an operand that may be the name of an action.
func (r *recorder) applyNamed(op operand, args []operand) {
	if op.expr != nil && op.expr.Kind == "name" {
		if def := r.ir.lookup(op.expr.ID); def != nil {
			r.call(def, args, op.expr.ID, op.in)
		}
		return
	}
	r.apply(op, args)
}

func (r *recorder) bound(args []*expr, s scope) []operand {
	w := walker{ir: r.ir, scope: s}
	return w.bound(args)
}

// variant reports whether e is certainly a variant built in this step.
func (r *recorder) variant(e *expr, s scope) bool {
	switch e.Opcode {
	case "variant":
		return true
	case "ite":
		return r.variant(e.Args[1], s) && r.variant(e.Args[2], s)
	case "matchVariant":
		for i := 2; i < len(e.Args); i += 2 {
			if e.Args[i].Kind != "lambda" || !r.variant(e.Args[i].Expr, s) {
				return false
			}
		}
		return true
	}
	if e.Kind == "let" {
		return r.variant(e.Expr, s)
	}
	def := r.ir.lookup(e.ID)
	if def == nil || e.Kind != "name" && e.Kind != "app" {
		return false
	}
	switch {
	case def.Kind == "param":
		op, ok := s.args[def.ID]
		return ok && e.Kind == "name" && r.variant(op.expr, op.in)
	case def.Kind == "def" && def.Qualifier != "nondet":
		body, inner := def.Expr, s.enter(def, e.ID)
		if body.Kind == "lambda" {
			body, inner = body.Expr, inner.bind(body, r.bound(e.Args, s))
		}
		return r.variant(body, inner)
	}
	return false
}

func typeName(t *typ) string {
	if t.Name != "" {
		return t.Name
	}
	return "its type"
}
