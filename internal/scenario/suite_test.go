package scenario

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSuiteFile(t *testing.T) {
	dir := t.TempDir()
	assertPath := filepath.Join(dir, "a.json")
	body := `{
	  "schema":"pomra.assertion.v0.1","scenario":"forged",
	  "subject":{"provider":"generic","merchant_ref":"m","payment_ref":"p","expected_authoritative_amount":1,"expected_authoritative_currency":"IRR"},
	  "precondition":{"payment_state":"pending","existing_credit_count":0},
	  "expectation":{"expected_delta_credit_count":0,"forbid_success_status":true,"require_completion":true},
	  "stimulus":{"repeat":1,"workers":1,"forged":true}
	}`
	if err := os.WriteFile(assertPath, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	suitePath := filepath.Join(dir, "s.json")
	_ = os.WriteFile(suitePath, []byte(`{"schema":"pomra.suite.v0.1","name":"t","files":["a.json"]}`), 0o644)
	s, list, err := LoadSuiteFile(suitePath)
	if err != nil || s.Name != "t" || len(list) != 1 {
		t.Fatalf("%+v %d %v", s, len(list), err)
	}
}
