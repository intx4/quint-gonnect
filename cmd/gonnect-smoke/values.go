package main

import (
	"errors"
	"fmt"
	"reflect"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/replay"
)

// These are the types that gonnect-gen generates for module values.
type (
	color string
	job   struct {
		ID   int    `itf:"id"`
		Name string `itf:"name"`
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
	tinted struct {
		Value color `itf:"value,payload"`
	}
	tagged struct {
		Value job `itf:"value,payload"`
	}
	pair   = gonnect.Tuple2[int, string]
	triple = gonnect.Tuple3[int, bool, string]
)

func (dot) isShape()    {}
func (circle) isShape() {}
func (box) isShape()    {}
func (tinted) isShape() {}
func (tagged) isShape() {}

type (
	msg    interface{ isMsg() }
	msgNum struct {
		Value int `itf:"value,payload"`
	}
	msgNil struct{}
)

func (msgNum) isMsg()         {}
func (msgNil) isMsg()         {}
func (msgNum) String() string { return "Num" }
func (msgNil) String() string { return "Nil" }

var msgs = replay.SumOf(map[string]msg{"Num": msgNum{}, "Nil": msgNil{}})

var shapes = replay.SumOf(map[string]shape{
	"Dot": dot{}, "Circle": circle{}, "Box": box{}, "Tinted": tinted{}, "Tagged": tagged{},
})

type values struct {
	Negative int                           `itf:"negative"`
	Largest  int                           `itf:"largest"`
	Word     string                        `itf:"word"`
	Flag     bool                          `itf:"flag"`
	Color    color                         `itf:"color"`
	Job      job                           `itf:"job"`
	Shapes   []shape                       `itf:"shapes"`
	Empty    []int                         `itf:"empty"`
	Nested   gonnect.Set[gonnect.Set[int]] `itf:"nested"`
	Pair     pair                          `itf:"pair"`
	Triple   triple                        `itf:"triple"`
	Some     *int                          `itf:"some"`
	None     *int                          `itf:"none"`
	ByPair   map[pair]int                  `itf:"byPair"`
	ByJob    map[job]color                 `itf:"byJob"`
}

var wantValues = values{
	Negative: -3,
	Largest:  9223372036854775807,
	Word:     "due è",
	Flag:     true,
	Color:    "Green",
	Job:      job{1, "a"},
	Shapes:   []shape{dot{}, circle{2}, box{3, 4}, tinted{"Red"}, tagged{job{5, "b"}}},
	Empty:    []int{},
	Nested:   gonnect.Set[gonnect.Set[int]]{{1}},
	Pair:     pair{V1: 6, V2: "c"},
	Triple:   triple{V1: 7, V2: false, V3: "d"},
	Some:     new(8),
	ByPair:   map[pair]int{{V1: 9, V2: "e"}: 10},
	ByJob:    map[job]color{{11, "f"}: "Red"},
}

const valuesState = "type State struct { " +
	"Negative int `itf:\"negative\"` " +
	"Largest int `itf:\"largest\"` " +
	"Word string `itf:\"word\"` " +
	"Flag bool `itf:\"flag\"` " +
	"Color Color `itf:\"color\"` " +
	"Job Job `itf:\"job\"` " +
	"Shapes []Shape `itf:\"shapes\"` " +
	"Empty []int `itf:\"empty\"` " +
	"Nested gonnect.Set[gonnect.Set[int]] `itf:\"nested\"` " +
	"Pair gonnect.Tuple2[int, string] `itf:\"pair\"` " +
	"Triple gonnect.Tuple3[int, bool, string] `itf:\"triple\"` " +
	"Some *int `itf:\"some\"` " +
	"None *int `itf:\"none\"` " +
	"ByPair map[gonnect.Tuple2[int, string]]int `itf:\"byPair\"` " +
	"ByJob map[Job]Color `itf:\"byJob\"` }"

// compareValues names every variable that has a wrong value.
func compareValues(got, want values) error {
	var problems []error
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	for i := range g.NumField() {
		if !reflect.DeepEqual(g.Field(i).Interface(), w.Field(i).Interface()) {
			problems = append(problems, fmt.Errorf("variable %s is %+v, want %+v", g.Type().Field(i).Tag.Get("itf"), g.Field(i), w.Field(i)))
		}
	}
	return errors.Join(problems...)
}
