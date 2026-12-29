package replay

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
)

func diffStates[S any](spec, impl S) string {
	return strings.Join(diff("", reflect.ValueOf(spec), reflect.ValueOf(impl)), "\n")
}

// TestDiffText fixes the text that README.md and docs/writing-specs.md quote.
func TestDiffText(t *testing.T) {
	type s = everything
	for _, test := range []struct {
		name       string
		spec, impl everything
		want       string
	}{
		{"int", s{Int: 5}, s{}, "int\n  spec: 5\n  impl: 0"},
		{"string", s{Str: "a"}, s{}, "str\n  spec: \"a\"\n  impl: \"\""},
		{"enum", s{Color: "Red"}, s{Color: "Green"}, "color\n  spec: Red\n  impl: Green"},
		{"option", s{Option: new(1)}, s{}, "option\n  spec: Some(1)\n  impl: None"},
		{"list", s{List: []int{1, 2}}, s{List: []int{2, 1}}, "list\n  spec: [1, 2]\n  impl: [2, 1]"},
		{"sum", s{Shape: circle{1}}, s{Shape: dot{}}, "shape\n  spec: circle{value: 1}\n  impl: dot{}"},
		{"tuple", s{Triple: gonnect.Tuple3[int, bool, gonnect.Set[string]]{V1: 1}}, s{}, "triple.V1\n  spec: 1\n  impl: 0"},
		{"key of the spec", s{ByInt: map[int]gonnect.Set[string]{6: {"a"}}}, s{},
			"module::byInt[6]\n  spec: Set(\"a\")\n  impl: <no such key>"},
		{"key of the implementation", s{}, s{ByInt: map[int]gonnect.Set[string]{6: nil}},
			"module::byInt[6]\n  spec: <no such key>\n  impl: Set()"},
		{"element of the implementation", s{Ints: gonnect.Set[int]{1}}, s{Ints: gonnect.Set[int]{2, 1}},
			"ints\n  only in impl: 2"},
		{"element of each", s{Ints: gonnect.Set[int]{1}}, s{Ints: gonnect.Set[int]{2}},
			"ints\n  only in spec: 1\n  only in impl: 2"},
		{"nil and empty", s{List: []int{}, Ints: gonnect.Set[int]{}}, s{}, ""},

		{"duplicate", s{Ints: gonnect.Set[int]{1, 2}}, s{Ints: gonnect.Set[int]{2, 1, 2}},
			"ints\n  duplicate in impl (2 times): 2"},
		{"duplicates that the spec does not have", s{Ints: gonnect.Set[int]{1}}, s{Ints: gonnect.Set[int]{2, 2, 2}},
			"ints\n  only in spec: 1\n  only in impl: 2\nints\n  duplicate in impl (3 times): 2"},
		{"duplicate in a map", s{ByInt: map[int]gonnect.Set[string]{6: {"a"}}}, s{ByInt: map[int]gonnect.Set[string]{6: {"a", "a"}}},
			"module::byInt[6]\n  duplicate in impl (2 times): \"a\""},
		{"duplicate in a set of a set", s{Groups: gonnect.Set[gonnect.Set[int]]{{1}}}, s{Groups: gonnect.Set[gonnect.Set[int]]{{1, 1}}},
			"groups[element Set(1)]\n  duplicate in impl (2 times): 1"},
		{"sets that are equal without order", s{Groups: gonnect.Set[gonnect.Set[int]]{{1, 2}}}, s{Groups: gonnect.Set[gonnect.Set[int]]{{1, 2}, {2, 1}}},
			"groups\n  duplicate in impl (2 times): Set(1, 2)"},
		{"duplicate in an option", s{OptionSet: &gonnect.Set[int]{1}}, s{OptionSet: &gonnect.Set[int]{1, 1}},
			"optionSet\n  duplicate in impl (2 times): 1"},
		{"duplicate in a tuple", s{Triple: gonnect.Tuple3[int, bool, gonnect.Set[string]]{V3: gonnect.Set[string]{"a"}}},
			s{Triple: gonnect.Tuple3[int, bool, gonnect.Set[string]]{V3: gonnect.Set[string]{"a", "a"}}},
			"triple.V3\n  duplicate in impl (2 times): \"a\""},
		{"duplicate in a payload", s{Shape: cloud{gonnect.Set[int]{1}}}, s{Shape: cloud{gonnect.Set[int]{1, 1}}},
			"shape.value\n  duplicate in impl (2 times): 1"},
		{"duplicate in a list of records", s{JobList: []job{{}, {Tags: gonnect.Set[string]{"a"}}}}, s{JobList: []job{{}, {Tags: gonnect.Set[string]{"a", "a"}}}},
			"jobList[1].tags\n  duplicate in impl (2 times): \"a\""},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := diffStates(test.spec, test.impl); got != test.want {
				t.Errorf("got\n%s\nwant\n%s", got, test.want)
			}
		})
	}
}

func TestNoDiffWithItself(t *testing.T) {
	check(t, func(r *rand.Rand) error {
		s := randomState(r)
		if got := diffStates(s, s); got != "" {
			return fmt.Errorf("diff of a state with itself:\n%s", got)
		}
		return nil
	})
}

func isGonnectSet(v reflect.Value) bool { return strings.HasPrefix(v.Type().String(), "gonnect.Set[") }

func TestOrderOfSetsDoesNotMatter(t *testing.T) {
	check(t, func(r *rand.Rand) error {
		s := randomState(r)
		shuffled := rebuild(s, func(_ string, v reflect.Value) {
			if isGonnectSet(v) {
				r.Shuffle(v.Len(), reflect.Swapper(v.Interface()))
			}
		})
		if got := diffStates(s, shuffled) + diffStates(shuffled, s); got != "" {
			return fmt.Errorf("%s\nfor the shuffled state %s", got, toITF(shuffled))
		}
		return nil
	})
}

// pick returns a state in which edit replaced one of the values that match, and
// the path of that value. It returns false if none matches.
func pick(r *rand.Rand, s everything, match func(reflect.Value) bool, edit func(reflect.Value)) (everything, string, bool) {
	total := 0
	rebuild(s, func(_ string, v reflect.Value) {
		if match(v) {
			total++
		}
	})
	if total == 0 {
		return s, "", false
	}
	chosen, at := r.Intn(total), ""
	edited := rebuild(s, func(path string, v reflect.Value) {
		if match(v) {
			if chosen == 0 {
				at = path
				edit(v)
			}
			chosen--
		}
	})
	return edited, at, true
}

func TestDuplicateInImplementationIsReported(t *testing.T) {
	check(t, func(r *rand.Rand) error {
		s := randomState(r)
		impl, path, ok := pick(r, s,
			func(v reflect.Value) bool { return isGonnectSet(v) && v.Len() > 0 },
			func(v reflect.Value) {
				v.Set(reflect.Append(v, v.Index(r.Intn(v.Len()))))
				r.Shuffle(v.Len(), reflect.Swapper(v.Interface()))
			})
		if !ok {
			return nil
		}
		got := diffStates(s, impl)
		if !strings.HasPrefix(got, path) || strings.Count(got, "\n  duplicate in impl (2 times): ") != 1 {
			return fmt.Errorf("want one duplicate at %s, got %q\nfor the implementation %s", path, got, toITF(impl))
		}
		return nil
	})
}

func TestChangedLeafIsReported(t *testing.T) {
	check(t, func(r *rand.Rand) error {
		s := randomState(r)
		impl, path, _ := pick(r, s,
			func(v reflect.Value) bool {
				return slices.Contains([]reflect.Kind{reflect.Int, reflect.String, reflect.Bool}, v.Kind())
			},
			func(v reflect.Value) {
				switch v.Kind() {
				case reflect.Int:
					v.SetInt(v.Int() + 1)
				case reflect.String:
					v.SetString(v.String() + "x")
				case reflect.Bool:
					v.SetBool(!v.Bool())
				}
			})
		got := diffStates(s, impl)
		if !slices.Contains(strings.Split(got, "\n"), path) {
			return fmt.Errorf("want a difference at %s, got %q\nfor the implementation %s", path, got, toITF(impl))
		}
		for line := range strings.SplitSeq(got, "\n") {
			if !strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, path) {
				return fmt.Errorf("only %s changed, but %s is reported", path, line)
			}
		}
		return nil
	})
}
