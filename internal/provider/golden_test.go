package provider

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestGoldenHMACMatchesRustFile(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	raw, err := os.ReadFile(filepath.Join(root, "testdata", "golden", "hmac_v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var g struct {
		Vectors []struct {
			Secret         string `json:"secret"`
			Body           string `json:"body"`
			TS             int64  `json:"ts"`
			Canonical      string `json:"canonical"`
			HexHmacSHA256  string `json:"hex_hmac_sha256"`
		} `json:"vectors"`
	}
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	v := g.Vectors[0]
	got := SignGeneric(v.Secret, v.Body, v.TS)
	if got != v.HexHmacSHA256 {
		t.Fatalf("got %s want %s", got, v.HexHmacSHA256)
	}
	ok, reason := VerifyGeneric(v.Secret, v.Body, got, v.TS, v.TS, 300)
	if !ok {
		t.Fatal(reason)
	}
}
