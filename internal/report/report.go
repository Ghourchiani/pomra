package report

import (
	"encoding/json"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/scenario"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
)

const Schema = "pomra.report.v0.1"

type Report struct {
	Schema    string            `json:"schema"`
	CreatedAt time.Time         `json:"created_at"`
	Results   []scenario.Result `json:"results"`
	Overall   verdict.Overall   `json:"overall"`
}

func Build(results []scenario.Result) Report {
	var items []verdict.Item
	for _, r := range results {
		items = append(items, r.Verdicts...)
	}
	return Report{
		Schema:    Schema,
		CreatedAt: time.Now().UTC(),
		Results:   results,
		Overall:   verdict.Combine(items),
	}
}

func (r Report) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}
