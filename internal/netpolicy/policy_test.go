package netpolicy

import (
	"path/filepath"
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

func TestAllowDenyIgnore(t *testing.T) {
	p := Default()
	p.DenyAdd("evil.example")
	p.IgnoreAdd("*.staging.example")
	p.AllowAdd("api.pay.example.com")

	if d, _ := p.Evaluate("https://evil.example/hook"); d != Deny {
		t.Fatalf("deny got %s", d)
	}
	if d, _ := p.Evaluate("https://x.staging.example/state"); d != Ignore {
		t.Fatalf("ignore got %s", d)
	}
	// allowlist non-empty → others denied
	if d, reason := p.Evaluate("https://other.com/x"); d != Deny || reason != "not_on_allowlist" {
		t.Fatalf("got %s %s", d, reason)
	}
	if d, _ := p.Evaluate("https://api.pay.example.com/w"); d != Allow {
		t.Fatalf("allow got %s", d)
	}
}

func TestUnlock(t *testing.T) {
	p := Default()
	p.DenyAdd("banned.test")
	p.Unlock("banned.test")
	if d, _ := p.Evaluate("http://banned.test/"); d != Allow {
		t.Fatalf("unlocked still %s", d)
	}
}

func TestPersist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "policy.json")
	p := Default()
	p.Scheme = validate.SchemeHTTPS
	p.DenyAdd("bad.host")
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got.Scheme != validate.SchemeHTTPS || len(got.DenyHosts) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestCIDRDeny(t *testing.T) {
	p := Default()
	p.DenyAdd("10.0.0.0/8")
	if d, _ := p.Evaluate("http://10.1.2.3/x"); d != Deny {
		t.Fatal(d)
	}
}
