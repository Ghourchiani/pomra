package notify

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBusFileAndLevels(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pt.log")
	b := New(Config{Enabled: true, MinLevel: Info, FilePath: path, AlertOnFail: true})
	defer b.Close()
	b.Info("hello", map[string]any{"k": 1})
	b.Verdict("forged", "FAIL", 2, "run1")
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		t.Fatalf("%v %s", err, raw)
	}
}

func TestDisabledNoop(t *testing.T) {
	b := New(DefaultConfig())
	b.Info("x", nil) // must not panic
}

func TestParseConfigMap(t *testing.T) {
	c := ParseConfigMap(map[string]string{"log": "true", "alert-webhook": "http://x", "log-level": "warn"})
	if !c.Enabled || c.WebhookURL == "" || c.MinLevel != Warn {
		t.Fatalf("%+v", c)
	}
}
