package replay

import (
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/quick"

	gonnect "github.com/intx4/quint-gonnect"
)

// Values as quint 0.35.0 writes them. The fragments come from two traces:
//   - values: `quint run --mbt --max-steps 0 --max-samples 1 --main values
//     --out-itf values.itf.json cmd/gonnect-smoke/specs/values.qnt`
//   - mongolock: state 7 of examples/mongolock/mongolockmbttest/testdata/mongolock/seed_0x5_trace_12.itf.json
type (
	valuesJob struct {
		ID   int    `itf:"id"`
		Name string `itf:"name"`
	}
	handle struct {
		ExpiresAt int    `itf:"expiresAt"`
		Key       string `itf:"key"`
		Proc      string `itf:"proc"`
	}
)

var quintValues = []struct {
	name, itf string
	out       any // what the fragment decodes to
}{
	{"values negative", `{"#bigint":"-3"}`, -3},
	{"values largest", `{"#bigint":"9223372036854775807"}`, 9223372036854775807},
	{"values word", `"due è"`, "due è"},
	{"values flag", `true`, true},
	{"values color", `{"tag":"Green","value":{"#tup":[]}}`, color("Green")},
	{"values job", `{"id":{"#bigint":"1"},"name":"a"}`, valuesJob{1, "a"}},
	{"values empty", `[]`, []int{}},
	{"values nested", `{"#set":[{"#set":[{"#bigint":"1"}]}]}`, gonnect.Set[gonnect.Set[int]]{{1}}},
	{"values pair", `{"#tup":[{"#bigint":"6"},"c"]}`, gonnect.Tuple2[int, string]{V1: 6, V2: "c"}},
	{"values triple", `{"#tup":[{"#bigint":"7"},false,"d"]}`, gonnect.Tuple3[int, bool, string]{V1: 7, V3: "d"}},
	{"values some", `{"tag":"Some","value":{"#bigint":"8"}}`, new(8)},
	{"values none", `{"tag":"None","value":{"#tup":[]}}`, (*int)(nil)},
	{"values byPair", `{"#map":[[{"#tup":[{"#bigint":"9"},"e"]},{"#bigint":"10"}]]}`,
		map[gonnect.Tuple2[int, string]]int{{V1: 9, V2: "e"}: 10}},
	{"values byJob", `{"#map":[[{"id":{"#bigint":"11"},"name":"f"},{"tag":"Red","value":{"#tup":[]}}]]}`,
		map[valuesJob]color{{11, "f"}: "Red"}},
	{"values shapes", `[{"tag":"Dot","value":{"#tup":[]}},{"tag":"Circle","value":{"#bigint":"2"}},{"tag":"Box","value":{"h":{"#bigint":"4"},"w":{"#bigint":"3"}}}]`,
		[]shape{dot{}, circle{2}, box{3, 4}}},
	{"mongolock handles", `{"#set":[{"expiresAt":{"#bigint":"4"},"key":"k","proc":"b"},{"expiresAt":{"#bigint":"6"},"key":"k","proc":"a"}]}`,
		gonnect.Set[handle]{{4, "k", "b"}, {6, "k", "a"}}},
	{"mongolock store", `{"#map":[["k",{"#bigint":"6"}]]}`, map[string]int{"k": 6}},
}

func TestDecodeQuintValues(t *testing.T) {
	for _, test := range quintValues {
		got := reflect.New(reflect.TypeOf(test.out)).Elem()
		if err := testDecoder.decode(parseITF(t, test.itf), got); err != nil {
			t.Errorf("%s: %v", test.name, err)
		} else if !reflect.DeepEqual(got.Interface(), test.out) {
			t.Errorf("%s: got %#v, want %#v", test.name, got, test.out)
		}
	}
}

// TestEncodeLikeQuint shows that the properties below use real encodings.
func TestEncodeLikeQuint(t *testing.T) {
	for _, test := range quintValues {
		if got := marshal(encode(reflect.ValueOf(test.out))); got != test.itf {
			t.Errorf("%s: encoded %s, quint writes %s", test.name, got, test.itf)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	check(t, func(r *rand.Rand) error {
		want := randomState(r)
		got, err := decodeAs[everything](t, toITF(want))
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("decoded %s", toITF(got))
		}
		return nil
	})
}

// check runs a property on random input. It names the seed that breaks it.
func check(t *testing.T, property func(*rand.Rand) error) {
	t.Helper()
	err := quick.Check(func(seed int64) bool {
		err := property(rand.New(rand.NewSource(seed)))
		if err != nil {
			t.Errorf("seed %d: %v\nstate: %s", seed, err, toITF(randomState(rand.New(rand.NewSource(seed)))))
		}
		return err == nil
	}, &quick.Config{MaxCount: 500})
	if err != nil {
		t.Error(err)
	}
}

func TestIntLimits(t *testing.T) {
	limit := new(big.Int).Lsh(big.NewInt(1), strconv.IntSize-1)
	check(t, func(r *rand.Rand) error {
		n := new(big.Int).Add(limit, big.NewInt(int64(r.Intn(7)-3)))
		if r.Intn(2) == 0 {
			n.Neg(n)
		}
		fits := n.Cmp(limit) < 0 && n.Cmp(new(big.Int).Neg(limit)) >= 0
		for _, itf := range []string{`{"#bigint":"` + n.String() + `"}`, n.String()} {
			got, err := decodeAs[int](t, itf)
			switch {
			case fits && (err != nil || strconv.Itoa(got) != n.String()):
				return fmt.Errorf("%s decoded to %d, %v", itf, got, err)
			case !fits && (err == nil || err.Error() != n.String()+" does not fit in a Go int"):
				return fmt.Errorf("%s decoded to %d, %v", itf, got, err)
			}
		}
		return nil
	})
}

func TestDecodeRejects(t *testing.T) {
	type lossy struct {
		Status string           `itf:"status"`
		Queue  gonnect.Set[int] `itf:"queue"`
	}
	state := func(status, queue string) string { return `{"status":` + status + `,"queue":` + queue + `}` }
	idle := `{"tag":"Idle","value":{"#tup":[]}}`
	for _, test := range []struct {
		name, want string
		decode     func() error
	}{
		{"a variant with a payload in a string",
			`status: the trace holds the variant Val with a payload, map[#bigint:5], which string would drop; use a pointer for an option, or an interface listed in Spec.Sums for another sum type`,
			func() error {
				_, err := decodeAs[lossy](t, state(`{"tag":"Val","value":{"#bigint":"5"}}`, `{"#set":[]}`))
				return err
			}},
		{"a list in a set",
			`queue: the trace holds a list, [map[#bigint:2] map[#bigint:1]], and gonnect.Set[int] would ignore its order; use []int`,
			func() error {
				_, err := decodeAs[lossy](t, state(idle, `[{"#bigint":"2"},{"#bigint":"1"}]`))
				return err
			}},
		{"a set in a type defined from gonnect.Set",
			`procs: the trace holds a set, and replay.procs would compare its elements in order; use exactly gonnect.Set[int]`,
			func() error {
				_, err := decodeAs[struct {
					Procs procs `itf:"procs"`
				}](t, `{"procs":{"#set":[{"#bigint":"1"}]}}`)
				return err
			}},
		{"a set in a slice",
			`procs: the trace holds a set, and []int would compare its elements in order; use exactly gonnect.Set[int]`,
			func() error {
				_, err := decodeAs[struct {
					Procs []int `itf:"procs"`
				}](t, `{"procs":{"#set":[{"#bigint":"1"}]}}`)
				return err
			}},
		{"a field without a tag",
			`the field Queue of replay.untaggedQueue has no itf tag, and the trace has no "Queue"; add the tag itf:"name", with the name that the spec uses`,
			func() error { _, err := decodeAs[untaggedQueue](t, state(idle, `[]`)); return err }},
		{"a field that is not exported",
			`the field hidden of replay.unexported is not exported, so it cannot be filled from the trace; export it or remove it`,
			func() error {
				_, err := decodeAs[unexported](t, `{"n":{"#bigint":"1"},"hidden":{"#bigint":"2"}}`)
				return err
			}},
		{"another sum type in an option",
			`want None or Some for *int, got the variant Circle`,
			func() error { _, err := decodeAs[*int](t, `{"tag":"Circle","value":{"#bigint":"5"}}`); return err }},
		{"a map key that Go cannot compare",
			`map key: Go cannot compare cloud{value: Set(1)}, so it cannot be the key of a map`,
			func() error {
				_, err := decodeAs[map[shape]int](t, `{"#map":[[{"tag":"Cloud","value":{"#set":[{"#bigint":"1"}]}},{"#bigint":"5"}]]}`)
				return err
			}},
		{"a variable without a field", `"queue" is in the trace but not in the Go type replay.statusOnly`,
			func() error { _, err := decodeAs[statusOnly](t, state(idle, `[]`)); return err }},
		{"a field without a variable", `"queue" is missing from the trace`,
			func() error { _, err := decodeAs[lossy](t, `{"status":"x"}`); return err }},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.decode(); err == nil || err.Error() != test.want {
				t.Errorf("got  %v\nwant %s", err, test.want)
			}
		})
	}
	if got, err := decodeAs[lossy](t, state(idle, `{"#set":[]}`)); err != nil || got.Status != "Idle" {
		t.Errorf("a variant without a payload decoded to %q, %v; want Idle", got.Status, err)
	}
}

// FuzzDecode decodes any JSON into each kind of type. An error is fine, a panic
// is not.
func FuzzDecode(f *testing.F) {
	for _, v := range quintValues {
		f.Add([]byte(v.itf))
	}
	// A map key that Go cannot hash. Random input does not find it in a minute.
	f.Add([]byte(`{"#map":[[{"tag":"Cloud","value":{"#set":[]}},{"#bigint":"5"}]]}`))
	for seed := range int64(5) {
		f.Add([]byte(toITF(randomState(rand.New(rand.NewSource(seed))))))
	}
	types := []reflect.Type{
		reflect.TypeFor[map[shape]int](),
		reflect.TypeFor[map[*int]bool](),
		reflect.TypeFor[struct{}](),
	}
	for _, v := range quintValues {
		types = append(types, reflect.TypeOf(v.out))
	}
	for i := range reflect.TypeFor[everything]().NumField() {
		types = append(types, reflect.TypeFor[everything]().Field(i).Type)
	}
	types = append(types, reflect.TypeFor[everything]())
	f.Fuzz(func(t *testing.T, data []byte) {
		dec := json.NewDecoder(strings.NewReader(string(data)))
		dec.UseNumber()
		var raw any
		if dec.Decode(&raw) != nil {
			return
		}
		for _, typ := range types {
			v := reflect.New(typ).Elem()
			if err := testDecoder.decode(raw, v); err == nil {
				diff("state", v, reflect.Zero(typ))
				diff("state", reflect.Zero(typ), v)
			}
		}
	})
}

// FuzzReadTrace reads any file as a trace, with and without an action variable.
func FuzzReadTrace(f *testing.F) {
	f.Add([]byte(`{"states":[{"#meta":{"index":3},"handles":{"#set":[{"expiresAt":{"#bigint":"4"},"key":"k","proc":"b"}]},"lastResult":{"tag":"Acquired","value":{"#tup":[]}},"mbt::actionTaken":"acquire","mbt::nondetPicks":{"h":{"tag":"None","value":{"#tup":[]}},"k":{"tag":"Some","value":"k"}}}]}`))
	f.Add([]byte(`{"states":[{"last":{"tag":"Deposit","value":{"k":"a"}}},{"last":{"tag":"Take","value":{"#bigint":"1"}}},{"last":{"tag":"Init","value":{"#tup":[]}}}]}`))
	type picks struct {
		K *string `itf:"k,optional"`
	}
	type state struct {
		Handles    gonnect.Set[handle] `itf:"handles"`
		LastResult color               `itf:"lastResult"`
	}
	file := filepath.Join(f.TempDir(), "trace.itf.json")
	f.Fuzz(func(t *testing.T, data []byte) {
		if err := os.WriteFile(file, data, 0o600); err != nil {
			t.Fatal(err)
		}
		for _, actionVar := range []string{"", "last"} {
			if steps, err := ReadTrace[picks, state](file, actionVar); err == nil && len(steps) == 0 {
				t.Errorf("no step and no error for action variable %q", actionVar)
			}
		}
	})
}

type procs gonnect.Set[int]

type statusOnly struct {
	Status string `itf:"status"`
}

type untaggedQueue struct {
	Status string `itf:"status"`
	Queue  []int
}

type unexported struct {
	N      int `itf:"n"`
	hidden int //nolint:unused // the decoder must refuse it
}
