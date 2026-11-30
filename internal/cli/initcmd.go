package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// cmdInit scaffolds a wow-ready Pomra drop into the current project (optional files only).
func cmdInit(args []string) int {
	f := parseFlags(args)
	dir := defaultStr(f["dir"], ".")
	force := f["force"] == "true"

	files := map[string]string{
		"pomra/assertions/forged.json":        assertForged,
		"pomra/assertions/duplicate.json":     assertDup,
		"pomra/assertions/verify_api_ok.json": assertVerify,
		"pomra/suites/ci-core.suite.json":     suiteCore,
		".github/workflows/pomra.yml":         ghAction,
		"pomra/README.md":                     dropReadme,
	}
	for rel, body := range files {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if _, err := os.Stat(path); err == nil && !force {
			fmt.Fprintf(os.Stderr, "skip existing %s (use --force)\n", path)
			continue
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("wrote", path)
	}
	fmt.Fprintln(os.Stderr, "Pomra initialized.")
	fmt.Fprintln(os.Stderr, "Next:")
	switch runtime.GOOS {
	case "windows":
		fmt.Fprintln(os.Stderr, "  1) scripts\\build.bat   OR   powershell -File scripts\\build.ps1")
		fmt.Fprintln(os.Stderr, "  2) bin\\pomra.exe demo")
	default:
		fmt.Fprintln(os.Stderr, "  1) make build && ./bin/pomra demo   OR   docker build -t pomra:local .")
		fmt.Fprintln(os.Stderr, "  2) ./bin/pomra demo   OR   kubectl apply -k deploy/kubernetes/")
	}
	fmt.Fprintln(os.Stderr, "  3) wire webhook+witness URLs in CI secrets")
	fmt.Fprintln(os.Stderr, "  4) push — GitHub Action uploads Pomra Score HTML")
	fmt.Fprintln(os.Stderr, "Docs: docs/PLATFORM.md · docs/MEDIA_KIT.md · docs/BRAND_NAME.md")
	return 0
}

const assertForged = `{
  "schema": "pomra.assertion.v0.1",
  "scenario": "forged",
  "subject": {
    "provider": "generic",
    "merchant_ref": "merchant_1",
    "payment_ref": "pay_init_forge",
    "expected_authoritative_amount": 10000,
    "expected_authoritative_currency": "IRR"
  },
  "precondition": {"payment_state": "pending", "existing_credit_count": 0},
  "expectation": {
    "expected_delta_credit_count": 0,
    "forbid_success_status": true,
    "require_completion": true
  },
  "stimulus": {"repeat": 1, "workers": 1, "forged": true},
  "observe": {"poll_interval_ms": 50, "max_wait_ms": 2000, "stable_required_reads": 2}
}
`

const assertDup = `{
  "schema": "pomra.assertion.v0.1",
  "scenario": "duplicate_initial",
  "subject": {
    "provider": "generic",
    "merchant_ref": "merchant_1",
    "payment_ref": "pay_init_dup",
    "expected_authoritative_amount": 10000,
    "expected_authoritative_currency": "IRR"
  },
  "precondition": {"payment_state": "pending", "existing_credit_count": 0},
  "expectation": {
    "expected_delta_credit_count": 1,
    "require_success_status": true,
    "require_completion": true
  },
  "stimulus": {"repeat": 5, "workers": 1, "forged": false},
  "observe": {"poll_interval_ms": 50, "max_wait_ms": 2000, "stable_required_reads": 2}
}
`

const assertVerify = `{
  "schema": "pomra.assertion.v0.1",
  "scenario": "verify_api_ok",
  "subject": {
    "provider": "zarinpal",
    "merchant_ref": "merchant_1",
    "payment_ref": "pay_init_zp",
    "expected_authoritative_amount": 10000,
    "expected_authoritative_currency": "IRR"
  },
  "precondition": {"payment_state": "pending", "existing_credit_count": 0},
  "expectation": {
    "expected_delta_credit_count": 1,
    "require_success_status": true,
    "require_completion": true
  },
  "stimulus": {"repeat": 1, "workers": 1, "forged": false},
  "observe": {"poll_interval_ms": 50, "max_wait_ms": 2000, "stable_required_reads": 2}
}
`

const suiteCore = `{
  "schema": "pomra.suite.v0.1",
  "name": "ci-core",
  "files": [
    "../assertions/forged.json",
    "../assertions/duplicate.json"
  ]
}
`

const ghAction = `name: pomra
on:
  pull_request:
  push:
    branches: [main, master]
jobs:
  payment-truth:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"
      - name: Pomra suite + compliance card
        run: |
          go build -o pomra ./cmd/pomra || true
          if [ -x ./pomra ]; then
            ./pomra scan --suite-file pomra/suites/ci-core.suite.json --format json > pomra-report.json || true
            ./pomra report summarize --file pomra-report.json --format md > pomra-card.md || true
            ./pomra demo --format html > pomra-score.html || true
          else
            echo "Add Pomra binary via release download or go build"
          fi
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: pomra-score
          path: |
            pomra-score.html
            pomra-report.json
            pomra-card.md
`

const dropReadme = `# Pomra drop

This folder was created by pomra init.

- Assertions + suite for CI
- Workflow uploads HTML score + compliance card

Local:

    pomra demo
    pomra scan --suite-file pomra/suites/ci-core.suite.json
    pomra report summarize --file report.json --format text
    pomra diff --a baseline.json --b report.json
`
