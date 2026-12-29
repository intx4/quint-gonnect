package gen

import (
	"cmp"
	"fmt"
	"go/token"
	"path/filepath"
	"strings"
)

// Target returns the file to generate and the name of its package. The flags -out
// and -package are empty if they are not set. A package has the name of its
// directory, unless both are set.
func Target(spec, out, pkg string) (file, name string, err error) {
	switch {
	case out == "":
		stem, err := goStem(spec)
		if err != nil {
			return "", "", err
		}
		name = cmp.Or(pkg, stem+"mbttest")
		out = filepath.Join(name, stem+"_gonnect.go")
	case pkg == "":
		dir, err := filepath.Abs(filepath.Dir(out))
		if err != nil {
			return "", "", err
		}
		name = filepath.Base(dir)
	default:
		name = pkg
	}
	if !token.IsIdentifier(name) {
		return "", "", fmt.Errorf("%q is not a valid Go package name; choose one with -package", name)
	}
	return out, name, nil
}

// goStem makes the file name of a spec usable in the names of a Go file, package
// and import path. The last of these allows only ASCII letters.
func goStem(spec string) (string, error) {
	base := strings.TrimSuffix(filepath.Base(spec), ".qnt")
	var b strings.Builder
	for _, r := range strings.ToLower(base) {
		switch {
		case 'a' <= r && r <= 'z', '0' <= r && r <= '9':
			b.WriteRune(r)
		case r == '-', r == '_', r == '.':
		default:
			return "", fmt.Errorf("the spec name %q contains %q, so it gives no Go package name; rename the spec or set -out", base, r)
		}
	}
	if b.Len() == 0 {
		return "", fmt.Errorf("the spec name %q has no letters, so it gives no Go package name; rename the spec or set -out", base)
	}
	return b.String(), nil
}
