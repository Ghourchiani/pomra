package provider

import "testing"

func TestSignVerifyGeneric(t *testing.T) {
	const secret = "whsec_test"
	const body = `{"id":"evt_1","type":"payment.captured"}`
	ts := int64(1700000000)
	sig := SignGeneric(secret, body, ts)
	ok, reason := VerifyGeneric(secret, body, sig, ts, ts, 300)
	if !ok {
		t.Fatalf("expected valid, got %s", reason)
	}
	ok, _ = VerifyGeneric(secret, body, "deadbeef", ts, ts, 300)
	if ok {
		t.Fatal("forged sig should fail")
	}
	ok, reason = VerifyGeneric(secret, body, sig, ts, ts+1000, 300)
	if ok || reason != "timestamp_skew" {
		t.Fatalf("want skew, got ok=%v reason=%s", ok, reason)
	}
}

func TestSignVerifyStripe(t *testing.T) {
	const secret = "whsec_stripe"
	const body = `{"id":"evt_2"}`
	ts := int64(1700000000)
	hdr := SignStripe(secret, body, ts)
	ok, reason := VerifyStripe(secret, body, hdr, ts, 300)
	if !ok {
		t.Fatalf("expected valid stripe sig, got %s (%s)", reason, hdr)
	}
}
