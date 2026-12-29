// Command gonnect-gen generates Go types and a Driver interface with one method
// per action from a Quint spec. Put this in a Go file next to the spec:
//
//	//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec bank.qnt
//
// It writes the package bankmbttest to bankmbttest/bank_gonnect.go, for your test
// to import.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/intx4/quint-gonnect/internal/gen"
	"github.com/intx4/quint-gonnect/internal/quint"
	"github.com/intx4/quint-gonnect/internal/quintversion"
)

func main() {
	var cfg gen.Config
	flag.StringVar(&cfg.Spec, "spec", "", "path of the Quint spec, relative to the directory of the go:generate line")
	flag.StringVar(&cfg.Out, "out", "", "Go file to write; missing directories are created\n"+
		"(default: <package>/<spec>_gonnect.go in the current directory, where <spec> is the\n"+
		"file name of the spec without .qnt, in lower case, without '-', '_' and '.')")
	flag.StringVar(&cfg.Package, "package", "", "package of the Go file\n"+
		"(default: the name of the directory of -out, or <spec>mbttest without -out)")
	flag.StringVar(&cfg.Main, "main", "", "main module (default: the file name)")
	flag.StringVar(&cfg.Init, "init", "", "init action (default: init)")
	flag.StringVar(&cfg.Step, "step", "", "step action (default: step)")
	flag.StringVar(&cfg.ActionVar, "action-var", "", "sum-typed state variable in which the spec records its last action, "+
		"instead of quint's --mbt metadata; adds the function RunTest")
	skip := flag.String("skip", "", "comma-separated state variables to leave out of State and of the state check, "+
		"named as in traces; the prefix of the main module is optional")
	flag.Parse()
	if cfg.Spec == "" {
		fmt.Fprintln(os.Stderr, "gonnect-gen: -spec is required")
		os.Exit(2)
	}
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "gonnect-gen: unexpected argument %q; name one spec with -spec, and quote a -skip list that contains spaces\n", flag.Arg(0))
		os.Exit(2)
	}
	cfg.Spec = filepath.Clean(cfg.Spec)
	if *skip != "" {
		for name := range strings.SplitSeq(*skip, ",") {
			cfg.Skip = append(cfg.Skip, strings.TrimSpace(name))
		}
	}
	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "gonnect-gen:", err)
		os.Exit(1)
	}
}

func run(cfg gen.Config) (err error) {
	if cfg.Out, cfg.Package, err = gen.Target(cfg.Spec, cfg.Out, cfg.Package); err != nil {
		return err
	}
	if cfg.Directive, err = readDirective(); err != nil {
		return err
	}
	if cfg.Quint, err = quint.Version(context.Background()); err != nil {
		return err
	}
	// Before the spec is read, since an unsupported quint may be why that fails.
	if !quintversion.Supports(cfg.Quint) {
		fmt.Fprintf(os.Stderr, "gonnect-gen: warning: gonnect supports quint %s, not the installed quint %s. To check yours, run\n"+
			"    %s\n"+
			"  If every check passes, you can ignore this warning. If one fails, you can go on, but a test can be wrong without a message.\n",
			quintversion.Supported, cfg.Quint, quintversion.SmokeCommand)
	}
	code, notes, err := gen.Generate(cfg)
	if err != nil {
		return err
	}
	for _, note := range notes {
		fmt.Fprintf(os.Stderr, "gonnect-gen: note: %s: %s\n", cfg.Spec, note)
	}
	if err := os.MkdirAll(filepath.Dir(cfg.Out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(cfg.Out, code, 0o644)
}

// readDirective finds the line that `go generate` is running, if it is.
func readDirective() (gen.Directive, error) {
	file := os.Getenv("GOFILE")
	number, err := strconv.Atoi(os.Getenv("GOLINE"))
	if file == "" || err != nil {
		return gen.Directive{}, nil
	}
	content, err := os.ReadFile(file)
	if err != nil {
		return gen.Directive{}, err
	}
	lines := strings.Split(string(content), "\n")
	if number < 1 || number > len(lines) {
		return gen.Directive{}, fmt.Errorf("$GOLINE %d is not in %s", number, file)
	}
	return gen.Directive{File: file, Line: strings.TrimSpace(lines[number-1])}, nil
}
