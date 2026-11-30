package provider

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

// Standard Webhooks (https://www.standardwebhooks.com/) — OPTIONAL dialect.
// Signed content: "{id}.{ts}.{body}" with header webhook-id / webhook-timestamp / webhook-signature (v1,<b64>).

func SignStandardWebhooks(secret, msgID, body string, ts int64) string {
	key := stdWebhookKey(secret)
	toSign := fmt.Sprintf("%s.%d.%s", msgID, ts, body)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(toSign))
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func VerifyStandardWebhooks(secret, msgID, body, header string, ts, now, maxSkewSec int64) (bool, string) {
	if maxSkewSec > 0 && abs64(now-ts) > maxSkewSec {
		return false, "timestamp_skew"
	}
	want := SignStandardWebhooks(secret, msgID, body, ts)
	wantSig := strings.TrimPrefix(want, "v1,")
	ok := false
	for _, part := range strings.Split(header, " ") {
		part = strings.TrimSpace(part)
		if !strings.HasPrefix(part, "v1,") {
			continue
		}
		got := strings.TrimPrefix(part, "v1,")
		if hmac.Equal([]byte(wantSig), []byte(got)) {
			ok = true
			break
		}
	}
	if !ok {
		return false, "bad_signature"
	}
	return true, ""
}

func stdWebhookKey(secret string) []byte {
	// Spec: secret may be whsec_ + base64
	s := strings.TrimPrefix(secret, "whsec_")
	if raw, err := base64.StdEncoding.DecodeString(s); err == nil && len(raw) > 0 {
		return raw
	}
	return []byte(secret)
}
