package scenario

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

const SuiteSchema = "pomra.suite.v0.1"

// Suite is a named multi-assertion pack for CI / QA.
type Suite struct {
	Schema     string      `json:"schema"`
	Name       string      `json:"name"`
	Assertions []Assertion `json:"assertions,omitempty"`
	Files      []string    `json:"files,omitempty"` // relative paths optional
}

// LoadSuiteFile loads suite JSON (inline assertions and/or file refs).
func LoadSuiteFile(path string) (Suite, []Assertion, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Suite{}, nil, err
	}
	if err := validate.BodySize(len(raw)); err != nil {
		return Suite{}, nil, err
	}
	var s Suite
	if err := json.Unmarshal(raw, &s); err != nil {
		return Suite{}, nil, fmt.Errorf("parse suite: %w", err)
	}
	if s.Schema == "" {
		s.Schema = SuiteSchema
	}
	if s.Schema != SuiteSchema {
		return Suite{}, nil, fmt.Errorf("unsupported suite schema %q", s.Schema)
	}
	if s.Name == "" {
		s.Name = filepath.Base(path)
	}
	var out []Assertion
	out = append(out, s.Assertions...)
	base := filepath.Dir(path)
	for _, rel := range s.Files {
		p := rel
		if !filepath.IsAbs(rel) {
			p = filepath.Join(base, rel)
		}
		a, err := LoadAssertionFile(p)
		if err != nil {
			return s, nil, fmt.Errorf("suite file %s: %w", rel, err)
		}
		out = append(out, a)
	}
	if len(out) == 0 {
		return s, nil, fmt.Errorf("suite %q: no assertions", s.Name)
	}
	if len(out) > 64 {
		return s, nil, fmt.Errorf("suite %q: too many assertions (%d; max 64)", s.Name, len(out))
	}
	for i := range out {
		out[i].Normalize()
		if err := out[i].Validate(); err != nil {
			return s, nil, fmt.Errorf("suite assertion[%d]: %w", i, err)
		}
	}
	return s, out, nil
}
