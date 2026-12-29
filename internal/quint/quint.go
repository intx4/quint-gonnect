// Package quint makes the calls of quint that a test run needs. gonnect-smoke
// checks quint through the same calls.
package quint

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Version returns the version of the installed quint, as quint prints it.
func Version(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "quint", "--version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("quint --version: %w\n%s", err, out)
	}
	return strings.TrimSpace(string(out)), nil
}

// Spec is what every call about one spec has in common.
type Spec struct {
	Dir  string // in which quint runs
	Path string // relative to Dir, so that traces do not record where the source tree is
	Main string // empty means quint's default
	Seed string
}

// ErrNoTrace means that quint succeeded and wrote no trace.
var ErrNoTrace = errors.New("produced no trace, so nothing can be replayed")

// Traces runs `quint run` or `quint test`, and returns the trace files that it
// writes to dir. Printed is the output of quint.
func (s Spec) Traces(ctx context.Context, dir, command string, args ...string) (files []string, printed string, err error) {
	args = s.args(command, append([]string{"--verbosity", "1", "--out-itf", filepath.Join(dir, "{seq}.itf.json")}, args...))
	out, err := s.command(ctx, args).CombinedOutput()
	if err != nil {
		return nil, string(out), fmt.Errorf("quint %s: %w", strings.Join(args, " "), err)
	}
	for {
		file := filepath.Join(dir, strconv.Itoa(len(files))+".itf.json")
		if _, err := os.Stat(file); errors.Is(err, fs.ErrNotExist) {
			break
		} else if err != nil {
			return nil, string(out), err
		}
		files = append(files, file)
	}
	if len(files) == 0 {
		return nil, string(out), fmt.Errorf("quint %s: %w", strings.Join(args, " "), ErrNoTrace)
	}
	return files, string(out), nil
}

// The verdicts of a failed `quint run` that do not stop a test run.
const (
	Violation   = "violation"
	NotObserved = "not observed"
)

// Verdict repeats a failed `quint run` to get its verdict in JSON, which it
// writes to dir. Quint exits with 1 for every failure, and --out silences the
// messages meant for people. The verdict is empty if quint gave none.
func (s Spec) Verdict(ctx context.Context, dir string, args ...string) string {
	file := filepath.Join(dir, "result.json")
	// The exit status repeats the failure that we are asking about.
	_ = s.command(ctx, s.args("run", append([]string{"--out", file}, args...))).Run()
	content, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	var result struct {
		Status string `json:"status"`
	}
	if json.Unmarshal(content, &result) != nil {
		return ""
	}
	return result.Status
}

func (s Spec) args(command string, args []string) []string {
	args = append([]string{command, s.Path, "--seed", s.Seed}, args...)
	if s.Main != "" {
		args = append(args, "--main", s.Main)
	}
	return args
}

func (s Spec) command(ctx context.Context, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "quint", args...)
	cmd.Dir = s.Dir
	return cmd
}

var violatedName = regexp.MustCompile(`(?m)^\s*❌\s*(\S.*?)\s*$`)

// Violated returns the names of the broken invariants, if quint printed them.
func Violated(printed string) []string {
	var names []string
	for _, m := range violatedName.FindAllStringSubmatch(printed, -1) {
		names = append(names, m[1])
	}
	return names
}
