package score

import (
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/report"
	"github.com/BTF-Kabir-2020/pomra/internal/scenario"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
)

func TestScoreFailCaps(t *testing.T) {
	r := report.Report{Results: []scenario.Result{
		{Overall: verdict.Overall{Code: verdict.Pass}},
		{Overall: verdict.Overall{Code: verdict.Pass}},
		{Overall: verdict.Overall{Code: verdict.Fail}},
	}}
	s := FromReport(r)
	if s.Failed != 1 || s.Score > 79 || s.Grade == "A" || s.Grade == "A+" {
		t.Fatalf("%+v", s)
	}
}

func TestScoreAllPass(t *testing.T) {
	r := report.Report{Results: []scenario.Result{
		{Overall: verdict.Overall{Code: verdict.Pass}},
		{Overall: verdict.Overall{Code: verdict.Pass}},
	}}
	s := FromReport(r)
	if s.Score != 100 || s.Grade != "A+" {
		t.Fatalf("%+v", s)
	}
	if Board(s, false) == "" {
		t.Fatal("board")
	}
}
