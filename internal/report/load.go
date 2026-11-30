package report

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// Load reads a pomra.report.v0.1 JSON file (stdout from scan/demo).
func Load(path string) (Report, error) {
	if path == "" {
		return Report{}, fmt.Errorf("report: path required")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Report{}, err
	}
	if err := validate.BodySize(len(raw)); err != nil {
		return Report{}, err
	}
	var r Report
	if err := json.Unmarshal(raw, &r); err != nil {
		return Report{}, fmt.Errorf("report: parse: %w", err)
	}
	if r.Schema == "" {
		r.Schema = Schema
	}
	return r, nil
}
