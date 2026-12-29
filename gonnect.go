// Package gonnect holds what a user of generated code touches: the options of
// a run, and Go counterparts of Quint types that Go lacks.
//
// Start from cmd/gonnect-gen. It reads a Quint spec and generates a
// package that your test imports. It has an interface Driver, with one method per
// action of the spec, and a function Run that replays the spec on your
// implementation of it.
package gonnect

// RunOptions tunes the generated function Run. The zero value is ready
// to use.
type RunOptions struct {
	Traces   int // 100 if zero
	MaxSteps int // Quint's default if zero

	// AllowUnexercised accepts actions that no trace reached. Otherwise they
	// fail the test, since it says nothing about them.
	AllowUnexercised bool

	// ObservationSamples is the number of traces that quint may try for each
	// observation of the spec, 10000 if zero. An observation that none of them
	// reaches fails the test, whatever AllowUnexercised says.
	ObservationSamples int
	// NoObservations does not look for the observations of the spec.
	NoObservations bool

	// Seed makes quint generate the same traces every time, such as "0x2a". It
	// is random if empty. The environment variable QUINT_SEED wins over it.
	Seed string

	// TraceDir holds the traces that failed. Later runs replay them first. Tests
	// with the same TraceDir replay each other's traces. If empty, it is
	// testdata/<name of the test> in the directory of the generated code.
	TraceDir string
	// NoSavedTraces neither saves failing traces nor replays saved ones.
	NoSavedTraces bool
}

// Set is a Quint set. Order does not matter when states are compared. An element
// that the driver's State returns twice fails the test, because a Quint set holds
// it once. If the implementation may hold duplicates by design, remove them in
// State. Set is a slice because Quint allows elements that Go cannot use as map
// keys, such as records holding lists.
type Set[T any] []T

// Tuple2 is a Quint pair.
type Tuple2[A, B any] struct {
	V1 A
	V2 B
}

// Tuple3 is a Quint triple. Longer tuples are generated as anonymous structs.
type Tuple3[A, B, C any] struct {
	V1 A
	V2 B
	V3 C
}
