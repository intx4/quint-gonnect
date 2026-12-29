package gen

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// sources knows the spec files: where each expression is, for error messages, and
// which files the spec consists of.
type sources struct {
	spec  string
	index struct {
		Files map[string]string             `json:"sourceIndex"`
		Map   map[string][3]json.RawMessage `json:"map"` // file, start, end
	}
}

type position struct{ Line, Col, Index int }

// loadSources asks quint for its source map. `parse` numbers expressions as
// `typecheck` does, which has no source map.
func loadSources(spec string) (*sources, error) {
	dir, err := os.MkdirTemp("", "gonnect-gen")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "map.json")
	out, err := exec.Command("quint", "parse", "--out", filepath.Join(dir, "ir.json"), "--source-map", path, spec).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("quint parse %s: %w\n%s", spec, err, out)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := &sources{spec: spec}
	if err := json.Unmarshal(content, &s.index); err != nil {
		return nil, fmt.Errorf("unexpected source map of quint parse: %w", err)
	}
	return s, nil
}

// hashes returns the SHA-256 of every file that quint read for the spec. The
// paths are relative to the same directory as the path of the spec.
func (s *sources) hashes() (map[string]string, error) {
	// Quint reports absolute paths, and node resolves links in the working directory.
	main := s.spec
	if !filepath.IsAbs(main) {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		if wd, err = filepath.EvalSymlinks(wd); err != nil {
			return nil, err
		}
		main = filepath.Join(wd, main)
	}
	sums := map[string]string{}
	for _, file := range s.index.Files {
		rel, err := filepath.Rel(filepath.Dir(main), file)
		if err != nil {
			return nil, err
		}
		path := filepath.Join(filepath.Dir(s.spec), rel)
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("quint read %s: %w", file, err)
		}
		sum := sha256.Sum256(content)
		sums[filepath.ToSlash(path)] = hex.EncodeToString(sum[:])
	}
	if sums[filepath.ToSlash(filepath.Clean(s.spec))] == "" {
		return nil, fmt.Errorf("the source map of quint parse does not list %s, so changes to the spec would go unnoticed", s.spec)
	}
	return sums, nil
}

func (s *sources) find(id int) (file string, start, end position, ok bool) {
	loc, ok := s.index.Map[strconv.Itoa(id)]
	if !ok || json.Unmarshal(loc[1], &start) != nil || json.Unmarshal(loc[2], &end) != nil {
		return "", start, end, false
	}
	file, ok = s.index.Files[string(loc[0])]
	return file, start, end, ok
}

func (s *sources) at(id int) string {
	file, start, _, ok := s.find(id)
	if !ok {
		return s.spec
	}
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, file); err == nil && filepath.IsLocal(rel) {
			file = rel
		}
	}
	return fmt.Sprintf("%s:%d:%d", file, start.Line+1, start.Col+1)
}

func (s *sources) text(id int) string {
	file, start, end, ok := s.find(id)
	if ok {
		content, err := os.ReadFile(file)
		if text := []rune(string(content)); err == nil && start.Index <= end.Index && end.Index < len(text) {
			return string(text[start.Index : end.Index+1])
		}
	}
	return "this argument"
}
