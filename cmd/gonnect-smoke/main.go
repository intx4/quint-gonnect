// Command gonnect-smoke checks the installed quint against what gonnect relies
// on. Run it if gonnect does not support your version of quint:
//
//	go run github.com/intx4/quint-gonnect/cmd/gonnect-smoke
//
// It exits with 0 if every check passes, with 1 if one fails, and with 2 if quint
// is missing or cannot run.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/intx4/quint-gonnect/internal/quint"
	"github.com/intx4/quint-gonnect/internal/quintversion"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: gonnect-smoke\n\nChecks the quint on the PATH against what gonnect relies on.")
	}
	flag.Parse()
	if flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	os.Exit(run(context.Background(), os.Stdout, os.Stderr))
}

func run(ctx context.Context, stdout, stderr io.Writer) int {
	version, err := quint.Version(ctx)
	if err != nil {
		fmt.Fprintln(stderr, "gonnect-smoke: cannot run quint:", err)
		return 2
	}
	dir, err := os.MkdirTemp("", "gonnect-smoke")
	if err != nil {
		fmt.Fprintln(stderr, "gonnect-smoke:", err)
		return 2
	}
	defer os.RemoveAll(dir)
	l, err := newLab(ctx, dir, version)
	if err != nil {
		fmt.Fprintln(stderr, "gonnect-smoke:", err)
		return 2
	}

	supported := quintversion.Supports(version)
	note := ""
	if !supported {
		note = " (not supported)"
	}
	fmt.Fprintf(stdout, "installed quint: %s%s\nsupported quint: %s\n\n", version, note, quintversion.Supported)

	failed := 0
	for i, err := range l.checkAll(cases) {
		c := cases[i]
		if err == nil {
			fmt.Fprintf(stdout, "PASS  %s: %s\n", c.name, c.relies)
			continue
		}
		failed++
		fmt.Fprintf(stdout, "FAIL  %s\n      gonnect relies on: %s\n      quint: %s\n      affected: %s\n",
			c.name, c.relies, strings.ReplaceAll(err.Error(), "\n", "\n        "), c.affects)
	}

	fmt.Fprintln(stdout)
	switch {
	case failed > 0:
		fmt.Fprintf(stdout, "%d of %d checks failed. You can go on with quint %s at your own risk: a test of an affected spec can be wrong without a message.\n",
			failed, len(cases), version)
		return 1
	case supported:
		fmt.Fprintf(stdout, "All %d checks passed. gonnect supports quint %s.\n", len(cases), version)
	default:
		fmt.Fprintf(stdout, "All %d checks passed. You can ignore the warning that gonnect does not support quint %s.\n", len(cases), version)
	}
	return 0
}
