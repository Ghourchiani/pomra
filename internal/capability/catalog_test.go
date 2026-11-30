package capability

import "testing"

func TestNothingMandatory(t *testing.T) {
	if !AssertNoneMandatory() {
		t.Fatal("a capability was marked mandatory — forbidden")
	}
	for _, c := range All() {
		if c.Mandatory {
			t.Fatalf("%s mandatory=true", c.ID)
		}
		if c.ID == "" || c.Kind == "" {
			t.Fatalf("incomplete cap: %+v", c)
		}
	}
}

func TestDoctor(t *testing.T) {
	d := Doctor("en")
	if !d.OK || d.MandatoryInfra == "" || len(d.CoreReady) == 0 {
		t.Fatalf("%+v", d)
	}
	if len(d.Advice) < 1 {
		t.Fatal("advice missing")
	}
	if len(d.Planned) != 0 {
		t.Fatalf("planned must be empty, got %v", d.Planned)
	}
	fa := Doctor("fa")
	if len(fa.Advice) < 1 || fa.Advice[0] == d.Advice[0] {
		t.Fatalf("expected FA advice differ: %v vs %v", fa.Advice, d.Advice)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (len(s) > 0 && (stringIndex(s, sub) >= 0)))
}

func stringIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
