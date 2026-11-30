package cli

import (
	"fmt"
	"os"

	"github.com/BTF-Kabir-2020/pomra/internal/notify"
	"github.com/BTF-Kabir-2020/pomra/internal/report"
	"github.com/BTF-Kabir-2020/pomra/internal/scenario"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

// cmdScanSuite runs a named multi-assertion suite (instrumented offline).
// Live URLs on the suite are not fan-out per assertion in v0.1 — use --targets-file for hosts.
func cmdScanSuite(path string, f map[string]string, bus *notify.Bus) int {
	suite, asserts, err := scenario.LoadSuiteFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "pomra: suite %q assertions=%d\n", suite.Name, len(asserts))
	var results []scenario.Result
	for _, a := range asserts {
		if a.Scenario == "verify_api_skip" || a.Scenario == "verify_api_ok" {
			led := witness.NewLedger()
			doVerify := a.Scenario == "verify_api_ok"
			results = append(results, scenario.RunVerifyAPIInstrumented(a, led, doVerify, true))
			continue
		}
		led := witness.NewLedger()
		results = append(results, scenario.RunInstrumented(a, led))
	}
	rep := report.Build(results)
	code := emit(rep, f["format"], bus)
	recordHistory(f, "suite", suite.Name, string(rep.Overall.Code), code, "", "", fmt.Sprintf("n=%d", len(asserts)))
	return code
}
