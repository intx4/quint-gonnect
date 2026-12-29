package replay

import (
	"fmt"
	"go/token"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	gonnect "github.com/intx4/quint-gonnect"
)

// format renders a decoded value. Two values of the same type are equal in the
// spec's sense exactly when they render the same: sets are sorted and
// deduplicated, and nil and empty collections look alike. A duplicate in a set is
// not visible here; see duplicates.
func format(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return "None"
		}
		return "Some(" + format(v.Elem()) + ")"
	case reflect.Interface:
		if v.IsNil() {
			return "<nil>"
		}
		return v.Elem().Type().Name() + format(v.Elem())
	case reflect.Struct:
		return "{" + formatFields(v) + "}"
	case reflect.Map:
		entries := formatEntries(v)
		parts := make([]string, 0, len(entries))
		for _, k := range slices.Sorted(maps.Keys(entries)) {
			parts = append(parts, k+": "+format(entries[k]))
		}
		return "Map(" + strings.Join(parts, ", ") + ")"
	case reflect.Slice:
		if isSet(v.Type()) {
			return "Set(" + strings.Join(formatSet(v), ", ") + ")"
		}
		parts := make([]string, v.Len())
		for i := range parts {
			parts[i] = format(v.Index(i))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case reflect.String:
		// An enum variant, or a string whose type is an alias. Without quotes
		// only if it is an identifier, so that no two values look the same.
		if v.Type() != reflect.TypeFor[string]() && token.IsIdentifier(v.String()) {
			return v.String()
		}
		return strconv.Quote(v.String())
	default:
		return fmt.Sprint(v)
	}
}

func formatFields(v reflect.Value) string {
	parts := make([]string, v.NumField())
	for i := range parts {
		name, _ := fieldTag(v.Type().Field(i))
		parts[i] = name + ": " + format(v.Field(i))
	}
	return strings.Join(parts, ", ")
}

func isSet(t reflect.Type) bool {
	return t.PkgPath() == reflect.TypeFor[gonnect.Set[int]]().PkgPath() && strings.HasPrefix(t.Name(), "Set[")
}

func formatSet(v reflect.Value) []string {
	items := make([]string, v.Len())
	for i := range items {
		items[i] = format(v.Index(i))
	}
	slices.Sort(items)
	return slices.Compact(items)
}

func formatEntries(v reflect.Value) map[string]reflect.Value {
	entries := map[string]reflect.Value{}
	for _, k := range v.MapKeys() {
		entries[format(k)] = v.MapIndex(k)
	}
	return entries
}

// diff lists the places where the two values differ, and the duplicates in the
// sets of the implementation. A set of the spec has none, since it comes from a
// Quint set.
func diff(path string, spec, impl reflect.Value) []string {
	return append(differences(path, spec, impl), duplicates(path, impl)...)
}

// duplicates lists the elements that a set in v holds more than once. It looks
// into every value, also where differences shows the value as a whole.
func duplicates(path string, v reflect.Value) []string {
	var lines []string
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			return duplicates(path, v.Elem())
		}
	case reflect.Struct:
		for i := range v.NumField() {
			lines = append(lines, duplicates(fieldPath(path, v.Type().Field(i)), v.Field(i))...)
		}
	case reflect.Map:
		entries := formatEntries(v)
		for _, k := range slices.Sorted(maps.Keys(entries)) {
			lines = append(lines, duplicates(path+"["+k+"]", entries[k])...)
		}
	case reflect.Slice:
		if !isSet(v.Type()) {
			for i := range v.Len() {
				lines = append(lines, duplicates(fmt.Sprintf("%s[%d]", path, i), v.Index(i))...)
			}
			return lines
		}
		equal := map[string][]reflect.Value{}
		for i := range v.Len() {
			text := format(v.Index(i))
			equal[text] = append(equal[text], v.Index(i))
		}
		for _, text := range slices.Sorted(maps.Keys(equal)) {
			if n := len(equal[text]); n > 1 {
				lines = append(lines, fmt.Sprintf("%s\n  duplicate in impl (%d times): %s", path, n, text))
			}
			for _, item := range equal[text] {
				lines = append(lines, duplicates(path+"[element "+text+"]", item)...)
			}
		}
	}
	return lines
}

func fieldPath(path string, f reflect.StructField) string {
	name, _ := fieldTag(f)
	return strings.TrimPrefix(path+"."+name, ".")
}

// differences lists the places where the two values differ, one per line,
// descending into records, maps and sets so that a line shows only what changed.
func differences(path string, spec, impl reflect.Value) []string {
	if format(spec) == format(impl) {
		return nil
	}
	var lines []string
	switch {
	case spec.Kind() == reflect.Struct:
		for i := range spec.NumField() {
			lines = append(lines, differences(fieldPath(path, spec.Type().Field(i)), spec.Field(i), impl.Field(i))...)
		}
	case spec.Kind() == reflect.Map:
		inSpec, inImpl := formatEntries(spec), formatEntries(impl)
		all := maps.Clone(inSpec)
		maps.Copy(all, inImpl)
		for _, k := range slices.Sorted(maps.Keys(all)) {
			at := path + "[" + k + "]"
			s, okSpec := inSpec[k]
			g, okImpl := inImpl[k]
			switch {
			case !okImpl:
				lines = append(lines, at+"\n  spec: "+format(s)+"\n  impl: <no such key>")
			case !okSpec:
				lines = append(lines, at+"\n  spec: <no such key>\n  impl: "+format(g))
			default:
				lines = append(lines, differences(at, s, g)...)
			}
		}
	case isSet(spec.Type()):
		inSpec, inImpl := formatSet(spec), formatSet(impl)
		lines = append(lines, path)
		for _, item := range inSpec {
			if !slices.Contains(inImpl, item) {
				lines = append(lines, "  only in spec: "+item)
			}
		}
		for _, item := range inImpl {
			if !slices.Contains(inSpec, item) {
				lines = append(lines, "  only in impl: "+item)
			}
		}
	default:
		lines = append(lines, path+"\n  spec: "+format(spec)+"\n  impl: "+format(impl))
	}
	return lines
}
