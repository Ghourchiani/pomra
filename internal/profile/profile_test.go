package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOfflineDefault(t *testing.T) {
	p, err := LoadFile("")
	if err != nil || p.Mode != "offline" || p.Provider != "generic" {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestLoadAndMerge(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.json")
	if err := os.WriteFile(path, []byte(`{"name":"ci","format":"sarif"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := LoadFile(path)
	if err != nil || p.Format != "sarif" {
		t.Fatalf("%+v %v", p, err)
	}
	p = MergeFlags(p, map[string]string{"webhook-url": "http://x", "witness-url": "http://y", "secret": "s"})
	if p.Mode != "live" {
		t.Fatal(p.Mode)
	}
	if err := p.ValidateLive(); err != nil {
		t.Fatal(err)
	}
}
