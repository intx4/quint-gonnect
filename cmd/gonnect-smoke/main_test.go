package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// smoke runs the command. Quint is a shell script to put before quint on the PATH,
// which finds the real one in $QUINT.
func smoke(t *testing.T, script string) (status int, stdout, stderr string) {
	t.Helper()
	if script != "" {
		real, err := exec.LookPath("quint")
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "quint"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("QUINT", real)
		t.Setenv("PATH", dir+string(filepath.ListSeparator)+os.Getenv("PATH"))
	}
	var out, problems strings.Builder
	status = run(t.Context(), &out, &problems)
	t.Logf("exit status %d\n%s%s", status, &out, &problems)
	return status, out.String(), problems.String()
}

// TestInstalledQuint keeps the cases true for the quint that CI installs.
func TestInstalledQuint(t *testing.T) {
	status, out, _ := smoke(t, "")
	if status != 0 || strings.Count(out, "\nPASS  ") != len(cases) {
		t.Errorf("want status 0 and %d checks that pass", len(cases))
	}
}

// TestOtherQuint uses a quint that names an action and encodes negative integers
// in another way.
func TestOtherQuint(t *testing.T) {
	status, out, _ := smoke(t, `[ "$1" = --version ] && echo 9.9.9 && exit
"$QUINT" "$@" || exit
for a; do case $a in */{seq}.itf.json)
	for f in "${a%/*}"/*.itf.json; do
		sed -e 's/"mbt::actionTaken":"inner"/"mbt::actionTaken":"outer"/g' -e 's/{"#bigint":"-3"}/"-3"/' "$f" >"$f.new" && mv "$f.new" "$f"
	done
esac; done`)
	if status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	var failed []string
	for _, m := range regexp.MustCompile(`(?m)^FAIL  (.*)$`).FindAllStringSubmatch(out, -1) {
		failed = append(failed, m[1])
	}
	if want := []string{"action-name", "values"}; !slices.Equal(failed, want) {
		t.Errorf("failed checks %q, want %q", failed, want)
	}
	for _, want := range []string{
		"installed quint: 9.9.9 (not supported)\n",
		"quint: steps of first_action: got  init | n=0; outer a=1 | n=1; outer b=2 | n=2; outer c=3 | n=3\n",
		"affected: every spec.",
		"state: negative: want an int for int, got -3\n",
		" checks failed. You can go on with quint 9.9.9 at your own risk",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q", want)
		}
	}
}

func TestNoQuint(t *testing.T) {
	t.Run("cannot run", func(t *testing.T) {
		status, _, problems := smoke(t, `[ "$1" = --version ] && echo 9.9.9 && exit; echo "no evaluator"; exit 1`)
		if status != 2 || !strings.Contains(problems, "quint cannot run a simple spec") || !strings.Contains(problems, "no evaluator") {
			t.Errorf("status %d, want 2 with the output of quint", status)
		}
	})
	t.Run("missing", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		if status, _, problems := smoke(t, ""); status != 2 || !strings.Contains(problems, "cannot run quint") {
			t.Errorf("status %d, want 2 with a reason", status)
		}
	})
}
