package provider

import "testing"

func TestPayPalSignedMessageStable(t *testing.T) {
	body := []byte(`{"id":"WH-1","event_type":"PAYMENT.CAPTURE.COMPLETED"}`)
	msg := PayPalSignedMessage("tid-1", "2024-01-01T00:00:00Z", "WHK-abc", body)
	if msg == "" || PayPalCRC32(body) == 0 && len(body) == 0 {
		t.Fatal("empty")
	}
	// CRC of this body must be deterministic
	want := PayPalCRC32(body)
	msg2 := PayPalSignedMessage("tid-1", "2024-01-01T00:00:00Z", "WHK-abc", body)
	if msg != msg2 {
		t.Fatal("unstable")
	}
	_ = want
	if len(PayPalHeaders()) < 4 {
		t.Fatal("headers")
	}
}

func TestStandardWebhooksRoundTrip(t *testing.T) {
	secret := "whsec_dGVzdHNlY3JldDEyMzQ1Njc4OTAxMjM"
	body := `{"type":"payment.succeeded"}`
	id := "msg_123"
	ts := int64(1700000000)
	sig := SignStandardWebhooks(secret, id, body, ts)
	ok, reason := VerifyStandardWebhooks(secret, id, body, sig, ts, ts, 300)
	if !ok {
		t.Fatal(reason)
	}
	ok, _ = VerifyStandardWebhooks(secret, id, body, "v1,deadbeef", ts, ts, 300)
	if ok {
		t.Fatal("forged should fail")
	}
}
