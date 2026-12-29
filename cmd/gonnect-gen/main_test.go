package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestUsage checks command lines that gonnect-gen must not run in part.
func TestUsage(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "gonnect-gen")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"no spec", nil, "gonnect-gen: -spec is required\n"},
		{"a second spec", []string{"-spec", "c.qnt", "extra.qnt"},
			"gonnect-gen: unexpected argument \"extra.qnt\"; name one spec with -spec, and quote a -skip list that contains spaces\n"},
		{"a space in -skip", []string{"-spec", "c.qnt", "-skip", "n,", "m"},
			"gonnect-gen: unexpected argument \"m\"; name one spec with -spec, and quote a -skip list that contains spaces\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			spec := "module c { var n: int var m: int action init = all { n' = 0, m' = 0 } action step = all { n' = n, m' = m } }"
			if err := os.WriteFile(filepath.Join(dir, "c.qnt"), []byte(spec), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(bin, tc.args...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if exit, ok := errors.AsType[*exec.ExitError](err); !ok || exit.ExitCode() != 2 {
				t.Errorf("want exit status 2, got %v", err)
			}
			if string(out) != tc.want {
				t.Errorf("got %q, want %q", out, tc.want)
			}
			if _, err := os.Stat(filepath.Join(dir, "cmbttest")); err == nil {
				t.Error("it wrote code")
			}
		})
	}
}
