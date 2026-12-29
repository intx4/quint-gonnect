package gen

import (
	"fmt"
	"go/token"
	"strings"
	"unicode"
)

// goTypes turns Quint types into Go types, collecting the named declarations
// they need.
type goTypes struct {
	ir       *ir
	typedefs []*decl
	taken    map[string]bool
	names    map[string]string // shape of a record or sum -> its Go name
	aliases  map[string]string // name and kind of a scalar alias -> its Go name
	decls    []goDecl
}

// goDecl is a generated type declaration.
type goDecl struct {
	Name, Doc string
	Kind      string // struct, enum, sum or alias
	Basic     string // Go type behind an alias
	Fields    []goField
	Variants  []goVariant
}

type goField struct{ Name, Type, Tag string }

type goVariant struct {
	Name, Tag string
	Fields    []goField
}

func newGoTypes(p *ir) *goTypes {
	g := &goTypes{ir: p, taken: map[string]bool{}, names: map[string]string{}, aliases: map[string]string{}}
	for _, m := range p.Modules {
		for _, d := range m.Declarations {
			if d.Kind == "typedef" && d.Type != nil {
				g.typedefs = append(g.typedefs, d)
			}
		}
	}
	return g
}

// goType returns the Go type for t. The name is what to call t if it is a
// record or sum that the spec did not name.
func (g *goTypes) goType(t *typ, name string) (string, error) {
	if t.Kind == "const" {
		if goName, err := g.alias(t); goName != "" || err != nil {
			return goName, err
		}
	}
	t, err := g.ir.resolve(t)
	if err != nil {
		return "", err
	}
	switch t.Kind {
	case "int", "bool":
		return t.Kind, nil
	case "str":
		return "string", nil
	case "list":
		elem, err := g.goType(t.Elem, name+"Item")
		return "[]" + elem, err
	case "set":
		elem, err := g.goType(t.Elem, name+"Item")
		return "gonnect.Set[" + elem + "]", err
	case "fun":
		if err := g.checkMapKey(t.Arg); err != nil {
			return "", err
		}
		key, err := g.goType(t.Arg, name+"Key")
		if err != nil {
			return "", err
		}
		value, err := g.goType(t.Res, name+"Value")
		return "map[" + key + "]" + value, err
	case "tup":
		fields, err := t.fields()
		if err != nil {
			return "", err
		}
		elems := make([]string, len(fields))
		for i, f := range fields {
			if elems[i], err = g.goType(f.typ, fmt.Sprintf("%sV%d", name, i+1)); err != nil {
				return "", err
			}
		}
		if len(elems) == 2 || len(elems) == 3 {
			return fmt.Sprintf("gonnect.Tuple%d[%s]", len(elems), strings.Join(elems, ", ")), nil
		}
		for i := range elems {
			elems[i] = fmt.Sprintf("V%d %s", i+1, elems[i])
		}
		return "struct{" + strings.Join(elems, "; ") + "}", nil
	case "rec", "sum":
		if some, ok := g.ir.option(t); ok {
			elem, err := g.goType(some, name)
			return "*" + elem, err
		}
		return g.named(t, name)
	default:
		return "", fmt.Errorf("%s: Quint type %q has no Go counterpart; annotate it in the spec if it is generic", name, t.Kind)
	}
}

// alias gives an alias of int, str or bool a Go type of its own, so that the
// compiler keeps a Proc and a Key apart. It returns "" for other aliases.
func (g *goTypes) alias(t *typ) (string, error) {
	r, err := g.ir.resolve(t)
	if err != nil {
		return "", err
	}
	basic := map[string]string{"int": "int", "bool": "bool", "str": "string"}[r.Kind]
	if basic == "" {
		return "", nil
	}
	def := g.ir.lookup(t.ID)
	key := def.Name + " " + basic
	if known, ok := g.aliases[key]; ok {
		return known, nil
	}
	name, err := g.claim(exported(def.Name))
	if err != nil {
		return "", err
	}
	g.aliases[key] = name
	g.decls = append(g.decls, goDecl{Name: name, Doc: def.Doc, Kind: "alias", Basic: basic})
	return name, nil
}

func (g *goTypes) named(t *typ, name string) (string, error) {
	key := g.ir.shape(t)
	if known, ok := g.names[key]; ok {
		return known, nil
	}
	doc := ""
	// Inference drops alias names, so match a bare record to its typedef.
	for _, d := range g.typedefs {
		if g.ir.shape(d.Type) == key {
			name, doc, t = exported(d.Name), d.Doc, d.Type
			break
		}
		if d.Type.ID == t.ID && t.ID != 0 { // an instance of a generic typedef
			name, doc = exported(d.Name), d.Doc
			break
		}
	}
	name, err := g.claim(name)
	if err != nil {
		return "", err
	}
	g.names[key] = name

	fields, err := t.fields()
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	decl := goDecl{Name: name, Doc: doc, Kind: "struct"}
	if t.Kind == "rec" {
		decl.Fields, err = g.structFields(fields, name)
		if err != nil {
			return "", err
		}
		g.decls = append(g.decls, decl)
		return name, nil
	}

	decl.Kind = "enum"
	for _, f := range fields {
		if !g.ir.isUnit(f.typ) {
			decl.Kind = "sum"
		}
	}
	for _, f := range fields {
		v := goVariant{Tag: f.name}
		if v.Name, err = g.claim(name + exported(f.name)); err != nil {
			return "", err
		}
		if !g.ir.isUnit(f.typ) {
			if v.Fields, err = g.payloadFields(f.typ, v.Name); err != nil {
				return "", err
			}
		}
		decl.Variants = append(decl.Variants, v)
	}
	g.decls = append(g.decls, decl)
	return name, nil
}

// payloadFields inlines an anonymous record payload into the variant's struct
// and wraps any other payload, named records included, in a Value field.
func (g *goTypes) payloadFields(t *typ, name string) ([]goField, error) {
	if t.Kind == "rec" {
		fields, err := t.fields()
		if err != nil {
			return nil, err
		}
		return g.structFields(fields, name)
	}
	goType, err := g.goType(t, name+"Value")
	return []goField{{Name: "Value", Type: goType, Tag: "value,payload"}}, err
}

func (g *goTypes) structFields(fields []field, owner string) ([]goField, error) {
	out := make([]goField, len(fields))
	seen := map[string]bool{}
	for i, f := range fields {
		name := exported(f.name)
		if !token.IsIdentifier(name) {
			return nil, fmt.Errorf("%s: %q has no Go counterpart; rename it in the spec", owner, f.name)
		}
		if seen[name] {
			return nil, fmt.Errorf("%s: two fields map to the Go name %s", owner, name)
		}
		seen[name] = true
		goType, err := g.goType(f.typ, owner+name)
		if err != nil {
			return nil, err
		}
		out[i] = goField{Name: name, Type: goType, Tag: f.name}
	}
	return out, nil
}

// checkMapKey rejects keys whose Go type has no usable ==.
func (g *goTypes) checkMapKey(t *typ) error {
	t, err := g.ir.resolve(t)
	if err != nil {
		return err
	}
	_, isOption := g.ir.option(t)
	if t.Kind == "set" || t.Kind == "list" || t.Kind == "fun" || isOption {
		return fmt.Errorf("a map key that is or contains a %s has no Go counterpart", t.Kind)
	}
	fields, err := t.fields()
	for _, f := range fields {
		if err := g.checkMapKey(f.typ); err != nil {
			return err
		}
	}
	return err
}

// claim reserves a Go name. A spec type that clashes with one of the names we
// generate ourselves, such as State, gets a Spec prefix.
func (g *goTypes) claim(name string) (string, error) {
	if g.taken[name] {
		name = "Spec" + name
	}
	if g.taken[name] {
		return "", fmt.Errorf("two spec names map to the Go name %s; rename one of them", name)
	}
	g.taken[name] = true
	return name, nil
}

// exported converts a Quint identifier to an exported Go one.
func exported(name string) string {
	var b strings.Builder
	upper := true
	for _, r := range name {
		if r == '_' || r == ':' {
			upper = true
			continue
		}
		if upper {
			r = unicode.ToUpper(r)
			upper = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

// param converts a Quint identifier to a Go parameter name. Driver methods
// already have the parameter ctx.
func param(name string) string {
	runes := []rune(exported(name))
	runes[0] = unicode.ToLower(runes[0])
	p := string(runes)
	if token.IsKeyword(p) || p == "ctx" {
		p += "_"
	}
	return p
}
