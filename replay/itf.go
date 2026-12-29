package replay

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"reflect"
	"strings"
)

// decoder converts parsed ITF JSON into Go values, driven by the Go type.
type decoder struct {
	sums map[reflect.Type]Sum
}

func newDecoder(sums []Sum) decoder {
	d := decoder{sums: map[reflect.Type]Sum{}}
	for _, s := range sums {
		d.sums[s.iface] = s
	}
	return d
}

// rawStep is one ITF state, split into what happened and what it led to.
type rawStep struct {
	action string
	picks  map[string]any
	state  map[string]any
}

func readTrace(path, actionVar string) ([]rawStep, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var trace struct {
		States []map[string]any `json:"states"`
	}
	dec := json.NewDecoder(f)
	dec.UseNumber()
	if err := dec.Decode(&trace); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(trace.States) == 0 {
		return nil, fmt.Errorf("%s has no states", path)
	}
	steps := make([]rawStep, len(trace.States))
	for i, state := range trace.States {
		s := rawStep{state: state}
		if actionVar != "" {
			raw, ok := state[actionVar]
			if !ok {
				return nil, fmt.Errorf("%s: state %d: %w", path, i, missingVariable(actionVar))
			}
			s.action, s.picks, err = recordedAction(raw)
		} else {
			s.action, s.picks, err = mbtAction(state)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: state %d: %w", path, i, err)
		}
		delete(state, "#meta")
		delete(state, "mbt::actionTaken")
		delete(state, "mbt::nondetPicks")
		delete(state, actionVar)
		steps[i] = s
	}
	return steps, nil
}

// TraceStep is one state of a trace, decoded into Go values.
type TraceStep[P, S any] struct {
	Action string
	Picks  P
	State  S
}

// ReadTrace decodes a trace file as a replay does, without a Table. P and S are
// the structs of the picks and of the state, with the `itf` tags of generated
// code. It exists for gonnect-smoke, which checks the traces of the installed quint.
func ReadTrace[P, S any](file, actionVar string, sums ...Sum) ([]TraceStep[P, S], error) {
	raw, err := readTrace(file, actionVar)
	if err != nil {
		return nil, err
	}
	dec := newDecoder(sums)
	steps := make([]TraceStep[P, S], len(raw))
	for i, r := range raw {
		steps[i].Action = r.action
		if err := dec.record(r.picks, reflect.ValueOf(&steps[i].Picks).Elem()); err != nil {
			return nil, fmt.Errorf("step %d, action %q: picks: %w", i, r.action, err)
		}
		if err := dec.record(r.state, reflect.ValueOf(&steps[i].State).Elem()); err != nil {
			return nil, fmt.Errorf("step %d, action %q: state: %w", i, r.action, err)
		}
	}
	return steps, nil
}

// missingVariable is the name of a state variable that a state of a trace lacks.
type missingVariable string

func (v missingVariable) Error() string {
	return fmt.Sprintf("%q is missing from the trace", string(v))
}

func mbtAction(state map[string]any) (string, map[string]any, error) {
	action, ok := state["mbt::actionTaken"].(string)
	if !ok {
		return "", nil, fmt.Errorf("no mbt::actionTaken in the trace")
	}
	all, ok := state["mbt::nondetPicks"].(map[string]any)
	if !ok {
		return "", nil, fmt.Errorf("no mbt::nondetPicks in the trace")
	}
	picks := map[string]any{}
	for name, raw := range all {
		tag, value, err := variant(raw)
		if err != nil {
			return "", nil, fmt.Errorf("pick %s: %w", name, err)
		}
		if tag == "Some" {
			picks[name] = value
		}
	}
	return action, picks, nil
}

// recordedAction reads an action that the spec itself stored as a sum type.
func recordedAction(raw any) (string, map[string]any, error) {
	tag, value, err := variant(raw)
	if err != nil {
		return "", nil, fmt.Errorf("action variable: %w", err)
	}
	if isUnit(value) {
		return tag, nil, nil
	}
	if rec, ok := value.(map[string]any); ok && isRecord(rec) {
		return tag, rec, nil
	}
	return tag, map[string]any{"value": value}, nil
}

func variant(raw any) (tag string, value any, err error) {
	obj, _ := raw.(map[string]any)
	tag, ok := obj["tag"].(string)
	if !ok {
		return "", nil, fmt.Errorf("want a sum type variant, got %v", raw)
	}
	return tag, obj["value"], nil
}

func isUnit(raw any) bool {
	obj, _ := raw.(map[string]any)
	tup, ok := obj["#tup"].([]any)
	return ok && len(tup) == 0
}

func isRecord(obj map[string]any) bool {
	for key := range obj {
		if strings.HasPrefix(key, "#") {
			return false
		}
	}
	_, hasTag := obj["tag"]
	_, hasValue := obj["value"]
	return len(obj) != 2 || !hasTag || !hasValue
}

func (d decoder) decode(raw any, out reflect.Value) error {
	mismatch := func(want string) error {
		return fmt.Errorf("want %s for %s, got %v", want, out.Type(), raw)
	}
	obj, _ := raw.(map[string]any)

	switch out.Kind() {
	case reflect.Bool:
		b, ok := raw.(bool)
		if !ok {
			return mismatch("a bool")
		}
		out.SetBool(b)

	case reflect.Int:
		digits, ok := obj["#bigint"].(string)
		if n, isNumber := raw.(json.Number); isNumber {
			digits, ok = n.String(), true
		}
		if !ok {
			return mismatch("an int")
		}
		n, ok := new(big.Int).SetString(digits, 10)
		if !ok {
			return mismatch("an int")
		}
		if !n.IsInt64() || out.OverflowInt(n.Int64()) {
			return fmt.Errorf("%s does not fit in a Go int", digits)
		}
		out.SetInt(n.Int64())

	case reflect.String:
		// A plain string, or an enum: a sum type whose variants carry nothing.
		if s, ok := raw.(string); ok {
			out.SetString(s)
			return nil
		}
		tag, payload, err := variant(raw)
		if err != nil {
			return mismatch("a string or variant")
		}
		if !isUnit(payload) {
			return fmt.Errorf("the trace holds the variant %s with a payload, %v, which %s would drop; "+
				"use a pointer for an option, or an interface listed in Spec.Sums for another sum type", tag, payload, out.Type())
		}
		out.SetString(tag)

	case reflect.Slice:
		items, isList := raw.([]any)
		if isList && isSet(out.Type()) {
			return fmt.Errorf("the trace holds a list, %v, and %s would ignore its order; use []%s", raw, out.Type(), out.Type().Elem())
		}
		if !isList {
			var ok bool
			if items, ok = obj["#set"].([]any); !ok {
				return mismatch("a list or set")
			}
			if !isSet(out.Type()) {
				return fmt.Errorf("the trace holds a set, and %s would compare its elements in order; use exactly gonnect.Set[%s]",
					out.Type(), out.Type().Elem())
			}
		}
		out.Set(reflect.MakeSlice(out.Type(), len(items), len(items)))
		for i, item := range items {
			if err := d.decode(item, out.Index(i)); err != nil {
				return fmt.Errorf("[%d]: %w", i, err)
			}
		}

	case reflect.Map:
		pairs, ok := obj["#map"].([]any)
		if !ok {
			return mismatch("a map")
		}
		out.Set(reflect.MakeMap(out.Type()))
		for _, p := range pairs {
			pair, ok := p.([]any)
			if !ok || len(pair) != 2 {
				return mismatch("a map of pairs")
			}
			key := reflect.New(out.Type().Key()).Elem()
			value := reflect.New(out.Type().Elem()).Elem()
			if err := d.decode(pair[0], key); err != nil {
				return fmt.Errorf("map key: %w", err)
			}
			if err := d.decode(pair[1], value); err != nil {
				return fmt.Errorf("[%s]: %w", format(key), err)
			}
			if !key.Comparable() {
				return fmt.Errorf("map key: Go cannot compare %s, so it cannot be the key of a map", format(key))
			}
			out.SetMapIndex(key, value)
		}

	case reflect.Pointer: // Option[T]
		tag, value, err := variant(raw)
		if err != nil {
			return err
		}
		if tag == "None" {
			out.SetZero()
			return nil
		}
		if tag != "Some" {
			return fmt.Errorf("want None or Some for %s, got the variant %s", out.Type(), tag)
		}
		out.Set(reflect.New(out.Type().Elem()))
		return d.decode(value, out.Elem())

	case reflect.Interface:
		tag, value, err := variant(raw)
		if err != nil {
			return err
		}
		typ, ok := d.sums[out.Type()].variants[tag]
		if !ok {
			return fmt.Errorf("%s has no variant %s", out.Type(), tag)
		}
		v := reflect.New(typ).Elem()
		if err := d.payload(value, v); err != nil {
			return fmt.Errorf("%s: %w", tag, err)
		}
		out.Set(v)

	case reflect.Struct:
		if tup, ok := obj["#tup"].([]any); ok {
			if len(tup) != out.NumField() {
				return mismatch(fmt.Sprintf("a tuple of %d", out.NumField()))
			}
			for i, item := range tup {
				if err := d.decode(item, out.Field(i)); err != nil {
					return fmt.Errorf("._%d: %w", i+1, err)
				}
			}
			return nil
		}
		if obj == nil {
			return mismatch("a record")
		}
		return d.record(obj, out)

	default:
		return fmt.Errorf("unsupported Go type %s", out.Type())
	}
	return nil
}

// payload fills a variant struct: either its single field tagged `payload`, or
// its fields from a record.
func (d decoder) payload(raw any, out reflect.Value) error {
	if out.NumField() == 1 {
		if _, opt := fieldTag(out.Type().Field(0)); opt == "payload" {
			return d.decode(raw, out.Field(0))
		}
	}
	return d.decode(raw, out)
}

// record is strict in both directions, a missing field and an unknown one, so that
// a trace which no longer fits the Go types fails instead of being partly ignored.
func (d decoder) record(obj map[string]any, out reflect.Value) error {
	known := map[string]bool{}
	for i := range out.NumField() {
		if !out.Type().Field(i).IsExported() {
			return fmt.Errorf("the field %s of %s is not exported, so it cannot be filled from the trace; export it or remove it",
				out.Type().Field(i).Name, out.Type())
		}
		name, opt := fieldTag(out.Type().Field(i))
		known[name] = true
		raw, present := obj[name]
		field := out.Field(i)
		if opt == "optional" {
			if !present {
				continue
			}
			field.Set(reflect.New(field.Type().Elem()))
			field = field.Elem()
		} else if !present {
			if err := untagged(out.Type(), out.Type().Field(i)); err != nil {
				return err
			}
			return fmt.Errorf("%q is missing from the trace", name)
		}
		if err := d.decode(raw, field); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	for name := range obj {
		if !known[name] {
			return fmt.Errorf("%q is in the trace but not in the Go type %s", name, out.Type())
		}
	}
	return nil
}

// untagged is the error for a field that the trace lacks, if the likely cause is
// that the field does not say its name in the spec. Generated fields always do.
func untagged(owner reflect.Type, f reflect.StructField) error {
	if tag, _, _ := strings.Cut(f.Tag.Get("itf"), ","); tag != "" {
		return nil
	}
	return fmt.Errorf("the field %[1]s of %[2]s has no itf tag, and the trace has no %[1]q; add the tag itf:\"name\", with the name that the spec uses",
		f.Name, owner)
}

func fieldTag(f reflect.StructField) (name, option string) {
	name, option, _ = strings.Cut(f.Tag.Get("itf"), ",")
	if name == "" {
		name = f.Name
	}
	return name, option
}
