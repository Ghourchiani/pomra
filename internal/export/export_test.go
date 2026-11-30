package export

import (
	"strings"
	"testing"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/report"
	"github.com/BTF-Kabir-2020/pomra/internal/scenario"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
)

func sample() report.Report {
	return report.Report{
		Schema:    report.Schema,
		CreatedAt: time.Unix(1700000000, 0).UTC(),
		Results: []scenario.Result{{
			Assertion: scenario.Assertion{Scenario: "forged"},
			Overall:   verdict.Overall{Code: verdict.Pass, ExitCode: 0, Message: "all PASS"},
		}},
		Overall: verdict.Overall{Code: verdict.Pass, ExitCode: 0, Message: "all PASS"},
	}
}

func TestRenderJSONDefault(t *testing.T) {
	b, err := Render(sample(), "")
	if err != nil || !strings.Contains(string(b), "pomra.report") {
		t.Fatalf("%v %s", err, b)
	}
}

func TestRenderSARIFHTML(t *testing.T) {
	b, err := Render(sample(), "sarif")
	if err != nil || !strings.Contains(string(b), "2.1.0") {
		t.Fatalf("%v %s", err, b)
	}
	b, err = Render(sample(), "html")
	if err != nil || !strings.Contains(string(b), "Pomra") || !strings.Contains(string(b), "Score") {
		t.Fatalf("%v %s", err, b)
	}
}
