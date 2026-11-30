package profile

import "testing"

func TestApplyLockProd(t *testing.T) {
	f := map[string]string{"tls-insecure": "true"}
	if err := ApplyLock(f, "prod"); err == nil {
		t.Fatal("expected forbid tls-insecure")
	}
	f = map[string]string{}
	if err := ApplyLock(f, "prod"); err != nil {
		t.Fatal(err)
	}
	if f["url-scheme"] != "https" || f["allow-private"] != "false" {
		t.Fatalf("%v", f)
	}
}

func TestApplyLockLab(t *testing.T) {
	f := map[string]string{}
	if err := ApplyLock(f, "lab"); err != nil {
		t.Fatal(err)
	}
	if f["allow-private"] != "true" {
		t.Fatal(f)
	}
}
