package replay

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
)

// everything has a field for each kind of type that gonnect-gen generates.
type everything struct {
	Int       int                                            `itf:"int"`
	Str       string                                         `itf:"str"`
	Flag      bool                                           `itf:"flag"`
	Owner     owner                                          `itf:"owner"`
	Color     color                                          `itf:"color"`
	Option    *int                                           `itf:"option"`
	OptionSet *gonnect.Set[int]                              `itf:"optionSet"`
	Nested    **int                                          `itf:"nested"`
	List      []int                                          `itf:"list"`
	Ints      gonnect.Set[int]                               `itf:"ints"`
	Groups    gonnect.Set[gonnect.Set[int]]                  `itf:"groups"`
	Jobs      gonnect.Set[job]                               `itf:"jobs"`
	JobList   []job                                          `itf:"jobList"`
	Shape     shape                                          `itf:"shape"`
	Shapes    gonnect.Set[shape]                             `itf:"shapes"`
	ByInt     map[int]gonnect.Set[string]                    `itf:"module::byInt"`
	ByPair    map[gonnect.Tuple2[int, string]]int            `itf:"byPair"`
	Triple    gonnect.Tuple3[int, bool, gonnect.Set[string]] `itf:"triple"`
	Quadruple struct{ V1, V2, V3, V4 int }                   `itf:"quadruple"`
}

type (
	owner string // type Owner = str
	color string // type Color = Red | Green
	job   struct {
		ID   int                 `itf:"id"`
		Tags gonnect.Set[string] `itf:"tags"`
		Note *string             `itf:"note"`
	}

	shape  interface{ isShape() }
	dot    struct{}
	circle struct {
		Value int `itf:"value,payload"`
	}
	box struct {
		W int `itf:"w"`
		H int `itf:"h"`
	}
	tagged struct {
		Value job `itf:"value,payload"`
	}
	cloud struct {
		Value gonnect.Set[int] `itf:"value,payload"`
	}
)

func (dot) isShape()    {}
func (circle) isShape() {}
func (box) isShape()    {}
func (tagged) isShape() {}
func (cloud) isShape()  {}

var shapes = map[string]shape{"Dot": dot{}, "Circle": circle{}, "Box": box{}, "Tagged": tagged{}, "Cloud": cloud{}}

var testDecoder = newDecoder([]Sum{SumOf(shapes)})

func parseITF(t testing.TB, text string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		t.Fatalf("%v in %s", err, text)
	}
	return raw
}

func decodeAs[T any](t testing.TB, text string) (T, error) {
	t.Helper()
	var out T
	err := testDecoder.decode(parseITF(t, text), reflect.ValueOf(&out).Elem())
	return out, err
}

// encode is the inverse of the decoder. TestEncodeLikeQuint checks it against
// output of quint.
func encode(v reflect.Value) any {
	unit := map[string]any{"#tup": []any{}}
	switch v.Kind() {
	case reflect.Bool:
		return v.Bool()
	case reflect.Int:
		return map[string]any{"#bigint": strconv.FormatInt(v.Int(), 10)}
	case reflect.String:
		if v.Type() == reflect.TypeFor[color]() {
			return map[string]any{"tag": v.String(), "value": unit}
		}
		return v.String()
	case reflect.Slice:
		items := make([]any, v.Len())
		for i := range items {
			items[i] = encode(v.Index(i))
		}
		if strings.HasPrefix(v.Type().String(), "gonnect.Set[") {
			return map[string]any{"#set": items}
		}
		return items
	case reflect.Map:
		pairs := []any{}
		for _, k := range v.MapKeys() {
			pairs = append(pairs, []any{encode(k), encode(v.MapIndex(k))})
		}
		slices.SortFunc(pairs, func(a, b any) int { return cmp.Compare(marshal(a), marshal(b)) })
		return map[string]any{"#map": pairs}
	case reflect.Pointer:
		if v.IsNil() {
			return map[string]any{"tag": "None", "value": unit}
		}
		return map[string]any{"tag": "Some", "value": encode(v.Elem())}
	case reflect.Interface:
		payload := v.Elem()
		for tag, variant := range shapes {
			if reflect.TypeOf(variant) != payload.Type() {
				continue
			}
			switch {
			case payload.NumField() == 0:
				return map[string]any{"tag": tag, "value": unit}
			case payload.Type().Field(0).Name == "Value":
				return map[string]any{"tag": tag, "value": encode(payload.Field(0))}
			default:
				return map[string]any{"tag": tag, "value": encode(payload)}
			}
		}
	case reflect.Struct:
		if v.Type().Field(0).Name == "V1" {
			items := make([]any, v.NumField())
			for i := range items {
				items[i] = encode(v.Field(i))
			}
			return map[string]any{"#tup": items}
		}
		record := map[string]any{}
		for i := range v.NumField() {
			record[v.Type().Field(i).Tag.Get("itf")] = encode(v.Field(i))
		}
		return record
	}
	panic(fmt.Sprintf("no encoding for %s", v.Type()))
}

func marshal(raw any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(raw); err != nil {
		panic(err)
	}
	return strings.TrimSpace(b.String())
}

func toITF[T any](v T) string { return marshal(encode(reflect.ValueOf(&v).Elem())) }

// randomState returns a small state. Its sets have distinct elements, sorted by
// their encoding, so that equal states have equal encodings.
func randomState(r *rand.Rand) everything {
	var s everything
	randomize(r, reflect.ValueOf(&s).Elem())
	return s
}

func randomize(r *rand.Rand, v reflect.Value) {
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(r.Intn(2) == 0)
	case reflect.Int:
		v.SetInt(int64(r.Intn(9) - 4))
	case reflect.String:
		words := []string{"", "a", "b", "due è", `say "hi"`, "Red"}
		if v.Type() == reflect.TypeFor[color]() {
			words = []string{"Red", "Green"}
		}
		v.SetString(words[r.Intn(len(words))])
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), r.Intn(4), 4))
		for i := range v.Len() {
			randomize(r, v.Index(i))
		}
		if strings.HasPrefix(v.Type().String(), "gonnect.Set[") {
			distinct := map[string]reflect.Value{}
			for i := range v.Len() {
				item := reflect.New(v.Type().Elem()).Elem()
				item.Set(v.Index(i))
				distinct[marshal(encode(item))] = item
			}
			v.SetLen(0)
			for _, key := range sortedKeys(distinct) {
				v.Set(reflect.Append(v, distinct[key]))
			}
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		for range r.Intn(4) {
			key, value := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
			randomize(r, key)
			randomize(r, value)
			v.SetMapIndex(key, value)
		}
	case reflect.Pointer:
		if r.Intn(2) == 0 {
			v.Set(reflect.New(v.Type().Elem()))
			randomize(r, v.Elem())
		}
	case reflect.Interface:
		tags := sortedKeys(shapes)
		variant := reflect.New(reflect.TypeOf(shapes[tags[r.Intn(len(tags))]])).Elem()
		randomize(r, variant)
		v.Set(variant)
	case reflect.Struct:
		for i := range v.NumField() {
			randomize(r, v.Field(i))
		}
	default:
		panic(fmt.Sprintf("no random %s", v.Type()))
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// rebuild returns a deep copy of a state, in which edit may replace any value
// below the root. The path is the one that a diff names for a change of the
// value: diff does not descend into lists, options, sum types and elements of
// sets.
func rebuild(s everything, edit func(path string, v reflect.Value)) everything {
	var out everything
	copyInto(reflect.ValueOf(&out).Elem(), reflect.ValueOf(s), "", true, edit)
	return out
}

func copyInto(out, in reflect.Value, path string, descend bool, edit func(string, reflect.Value)) {
	at := func(step string) string {
		if !descend {
			return path
		}
		return strings.TrimPrefix(path+step, ".")
	}
	switch in.Kind() {
	case reflect.Slice:
		out.Set(reflect.MakeSlice(in.Type(), in.Len(), in.Len()))
		for i := range in.Len() {
			copyInto(out.Index(i), in.Index(i), path, false, edit)
		}
	case reflect.Map:
		out.Set(reflect.MakeMap(in.Type()))
		byKey := map[string]reflect.Value{}
		for _, k := range in.MapKeys() {
			byKey[keyText(k)] = k
		}
		for _, text := range sortedKeys(byKey) {
			value := reflect.New(in.Type().Elem()).Elem()
			copyInto(value, in.MapIndex(byKey[text]), at("["+text+"]"), descend, edit)
			out.SetMapIndex(byKey[text], value)
		}
	case reflect.Pointer:
		if !in.IsNil() {
			out.Set(reflect.New(in.Type().Elem()))
			copyInto(out.Elem(), in.Elem(), path, false, edit)
		}
	case reflect.Interface:
		variant := reflect.New(in.Elem().Type()).Elem()
		copyInto(variant, in.Elem(), path, false, edit)
		out.Set(variant)
	case reflect.Struct:
		for i := range in.NumField() {
			f := in.Type().Field(i)
			name := cmp.Or(f.Tag.Get("itf"), f.Name)
			copyInto(out.Field(i), in.Field(i), at("."+name), descend, edit)
		}
	default:
		out.Set(in)
	}
	edit(path, out)
}

func keyText(k reflect.Value) string {
	if pair, ok := k.Interface().(gonnect.Tuple2[int, string]); ok {
		return fmt.Sprintf("{V1: %d, V2: %q}", pair.V1, pair.V2)
	}
	return fmt.Sprint(k)
}
