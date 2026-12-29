package gen

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The subset of quint's typed IR (`quint typecheck --out`) that we read.

type ir struct {
	Modules []module `json:"modules"`
	// Table resolves a name or operator use, by expression id, to its definition.
	Table map[string]*decl `json:"table"`
	// Types holds the inferred type of every expression and definition, by id.
	Types map[string]struct {
		Type *typ `json:"type"`
	} `json:"types"`
}

type module struct {
	Name         string  `json:"name"`
	Declarations []*decl `json:"declarations"`
}

type decl struct {
	ID             int      `json:"id"`
	Kind           string   `json:"kind"` // def, var, typedef, param, ...
	Name           string   `json:"name"`
	Qualifier      string   `json:"qualifier"` // for def: action, nondet, val, ...
	Doc            string   `json:"doc"`
	Expr           *expr    `json:"expr"`
	Type           *typ     `json:"type"`
	TypeAnnotation *typ     `json:"typeAnnotation"`
	Params         []string `json:"params"` // type parameters of a typedef

	// For import, instance and export: the module, the name after `as`, and the
	// single definition or `*`.
	ProtoName     string `json:"protoName"`
	QualifiedName string `json:"qualifiedName"`
	DefName       string `json:"defName"`

	// In the lookup table: the import or instance through which a name reached
	// the module that uses it.
	ImportedFrom *decl    `json:"importedFrom"`
	Namespaces   []string `json:"namespaces"`
}

type expr struct {
	ID     int     `json:"id"`
	Kind   string  `json:"kind"` // name, app, let, lambda, or a literal
	Name   string  `json:"name"`
	Value  any     `json:"value"` // of a literal
	Opcode string  `json:"opcode"`
	Args   []*expr `json:"args"`
	Params []struct {
		ID             int    `json:"id"`
		Name           string `json:"name"`
		TypeAnnotation *typ   `json:"typeAnnotation"`
	} `json:"params"`
	Opdef *decl `json:"opdef"`
	Expr  *expr `json:"expr"`
}

type typ struct {
	ID     int    `json:"id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Arg    *typ   `json:"arg"`
	Res    *typ   `json:"res"`
	Elem   *typ   `json:"elem"`
	Fields *row   `json:"fields"`
}

type row struct {
	Kind   string `json:"kind"`
	Fields []struct {
		Name string `json:"fieldName"`
		Type *typ   `json:"fieldType"`
	} `json:"fields"`
	Other *row `json:"other"`
}

type field struct {
	name string
	typ  *typ
}

// fields flattens a row. It fails on a row that inference left open.
func (t *typ) fields() ([]field, error) {
	var out []field
	for r := t.Fields; r != nil && r.Kind != "empty"; r = r.Other {
		if r.Kind != "row" {
			return nil, fmt.Errorf("type is not fully known; annotate it in the spec")
		}
		for _, f := range r.Fields {
			out = append(out, field{f.Name, f.Type})
		}
	}
	return out, nil
}

// open reports whether t is or contains a row that inference left open.
func (p *ir) open(t *typ) bool {
	if t == nil {
		return false
	}
	if r, err := p.resolve(t); err == nil {
		t = r
	}
	fields, err := t.fields()
	return err != nil || p.open(t.Elem) || p.open(t.Arg) || p.open(t.Res) ||
		slices.ContainsFunc(fields, func(f field) bool { return p.open(f.typ) })
}

// resolve follows type aliases to a structural type.
func (p *ir) resolve(t *typ) (*typ, error) {
	for t.Kind == "const" {
		def := p.lookup(t.ID)
		if def == nil || def.Type == nil {
			return nil, fmt.Errorf("type %s has no definition", t.Name)
		}
		t = def.Type
	}
	return t, nil
}

// constructor returns the definition of a variant of the named sum type, which
// quint puts into the module of the type.
func (p *ir) constructor(sum *typ, variant string) *decl {
	typedef := p.lookup(sum.ID)
	for _, m := range p.Modules {
		if typedef == nil || !slices.ContainsFunc(m.Declarations, func(d *decl) bool { return d.ID == typedef.ID }) {
			continue
		}
		for _, d := range m.Declarations {
			if d.Kind == "def" && d.Name == variant {
				return d
			}
		}
	}
	return nil
}

func (p *ir) isUnit(t *typ) bool {
	t, err := p.resolve(t)
	if err != nil || t.Kind != "tup" {
		return false
	}
	fields, err := t.fields()
	return err == nil && len(fields) == 0
}

// option reports whether t is the conventional Option type, and of what.
func (p *ir) option(t *typ) (*typ, bool) {
	if t.Kind != "sum" {
		return nil, false
	}
	fields, err := t.fields()
	if err != nil || len(fields) != 2 {
		return nil, false
	}
	some, none := fields[0], fields[1]
	if some.name == "None" {
		some, none = none, some
	}
	if some.name == "Some" && none.name == "None" && p.isUnit(none.typ) {
		return some.typ, true
	}
	return nil, false
}

// shape is a key for structural equality of types, which is the equality that
// Quint uses. It looks through aliases, because inference may drop them.
func (p *ir) shape(t *typ) string {
	if r, err := p.resolve(t); err == nil {
		t = r
	}
	switch t.Kind {
	case "const", "var":
		return t.Kind + " " + t.Name
	case "list", "set":
		return t.Kind + "[" + p.shape(t.Elem) + "]"
	case "fun":
		return "(" + p.shape(t.Arg) + "->" + p.shape(t.Res) + ")"
	case "rec", "tup", "sum":
		fields, _ := t.fields()
		parts := make([]string, len(fields))
		for i, f := range fields {
			parts[i] = f.name + ":" + p.shape(f.typ)
		}
		if t.Kind == "rec" {
			slices.Sort(parts)
		}
		return t.Kind + "{" + strings.Join(parts, ",") + "}"
	default:
		return t.Kind
	}
}

func (p *ir) lookup(id int) *decl { return p.Table[strconv.Itoa(id)] }

func (p *ir) typeOf(id int) *typ { return p.Types[strconv.Itoa(id)].Type }

// unknownDeclaration matches the parse error of a quint older than the declaration.
var unknownDeclaration = regexp.MustCompile(`input '(invariant|observation)'`)

func loadIR(spec string) (*ir, error) {
	dir, err := os.MkdirTemp("", "gonnect-gen")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "ir.json")
	if out, err := exec.Command("quint", "typecheck", "--out", path, spec).CombinedOutput(); err != nil {
		// With --out, quint puts its diagnostics in the file and prints nothing.
		problems := string(out) + irErrors(path)
		hint := ""
		if m := unknownDeclaration.FindStringSubmatch(problems); m != nil {
			hint = "if that `" + m[1] + "` declaration is correct, the installed quint is too old for it; upgrade quint"
		}
		return nil, fmt.Errorf("quint typecheck %s: %w\n%s%s", spec, err, problems, hint)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p ir
	if err := json.Unmarshal(content, &p); err != nil {
		return nil, fmt.Errorf("unexpected output of quint typecheck: %w", err)
	}
	return &p, nil
}

func irErrors(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var out struct {
		Errors []struct {
			Explanation string `json:"explanation"`
		} `json:"errors"`
	}
	if json.Unmarshal(content, &out) != nil {
		return ""
	}
	var b strings.Builder
	for _, e := range out.Errors {
		b.WriteString(e.Explanation + "\n")
	}
	return b.String()
}
