// Package quintversion says which versions of quint gonnect supports.
package quintversion

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Supported is the constraint on the version of quint, and the only place that
// states it. Widen it only to versions on which gonnect-smoke and the tests pass.
//
// A constraint is a list of alternatives, separated by `||`. An alternative is a
// list of terms, separated by commas, that must all hold. A term is an operator
// and a version, such as `>= 0.35.0`. The operators are =, >, >=, < and <=, and a
// term without one means =. The patch number can be x, which stands for every
// patch of that minor version:
//
//	0.35.x      0.35.0 up to, but not including, 0.36.0
//	>= 0.35.x   0.35.0 or later
//	>  0.35.x   0.36.0 or later
//	<= 0.35.x   before 0.36.0
//	<  0.35.x   before 0.35.0
//
// For example: `>= 0.35.x, < 0.39.3 || 0.40.1`.
const Supported = "0.35.0"

// SmokeCommand checks the installed quint against what gonnect relies on.
const SmokeCommand = "go run github.com/intx4/quint-gonnect/cmd/gonnect-smoke"

// Supports reports whether gonnect supports the installed version, as quint
// prints it. It supports no version that is not MAJOR.MINOR.PATCH, such as a
// prerelease.
func Supports(installed string) bool {
	c, err := Parse(Supported)
	if err != nil {
		panic(err) // TestSupported parses the constant
	}
	return c.Allows(installed)
}

// Constraint is a parsed constraint: alternatives, each of which is the
// intersection of its ranges.
type Constraint [][]span

type version [3]int

// span holds the versions from min up to, but not including, max.
type span struct {
	min, max version
	noMax    bool
}

var (
	number  = `(0|[1-9][0-9]*)`
	term    = regexp.MustCompile(`^(=|>=|>|<=|<|)\s*` + number + `\.` + number + `\.(0|[1-9][0-9]*|x)$`)
	release = regexp.MustCompile(`^` + number + `\.` + number + `\.` + number + `$`)
)

// Parse reads a constraint. Supported describes the syntax.
func Parse(constraint string) (Constraint, error) {
	var c Constraint
	for alternative := range strings.SplitSeq(constraint, "||") {
		var spans []span
		for text := range strings.SplitSeq(alternative, ",") {
			s, err := parseTerm(strings.TrimSpace(text))
			if err != nil {
				return nil, fmt.Errorf("version constraint %q: %w", constraint, err)
			}
			spans = append(spans, s)
		}
		c = append(c, spans)
	}
	return c, nil
}

func parseTerm(text string) (span, error) {
	m := term.FindStringSubmatch(text)
	if m == nil {
		return span{}, fmt.Errorf("%q is not an operator and a version, such as >= 0.35.0 or 0.35.x", text)
	}
	patch := m[4]
	if patch == "x" {
		patch = "0"
	}
	first, err := parseVersion(m[2], m[3], patch)
	if err != nil {
		return span{}, err
	}
	// The first version after the ones that the term names.
	next := version{first[0], first[1], first[2] + 1}
	if m[4] == "x" {
		next = version{first[0], first[1] + 1, 0}
	}
	switch m[1] {
	case ">=":
		return span{min: first, noMax: true}, nil
	case ">":
		return span{min: next, noMax: true}, nil
	case "<=":
		return span{max: next}, nil
	case "<":
		return span{max: first}, nil
	default:
		return span{min: first, max: next}, nil
	}
}

func parseVersion(parts ...string) (v version, err error) {
	for i, part := range parts {
		if v[i], err = strconv.Atoi(part); err != nil {
			return v, err
		}
	}
	return v, nil
}

// Allows reports whether the constraint holds for a version MAJOR.MINOR.PATCH.
// It holds for no other text.
func (c Constraint) Allows(installed string) bool {
	m := release.FindStringSubmatch(installed)
	if m == nil {
		return false
	}
	v, err := parseVersion(m[1:]...)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(c, func(spans []span) bool {
		return !slices.ContainsFunc(spans, func(s span) bool { return !s.contains(v) })
	})
}

func (s span) contains(v version) bool {
	return slices.Compare(v[:], s.min[:]) >= 0 && (s.noMax || slices.Compare(v[:], s.max[:]) < 0)
}
