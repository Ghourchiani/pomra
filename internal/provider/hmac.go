package provider

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// SignGeneric builds hex(HMAC_SHA256(secret, "{ts}.{body}")).
func SignGeneric(secret, body string, ts int64) string {
	msg := fmt.Sprintf("%d.%s", ts, body)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(msg))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyGeneric checks signature and optional skew window.
func VerifyGeneric(secret, body, sig string, ts, now, maxSkewSec int64) (bool, string) {
	if maxSkewSec > 0 && abs64(now-ts) > maxSkewSec {
		return false, "timestamp_skew"
	}
	expected := SignGeneric(secret, body, ts)
	if !hmac.Equal([]byte(expected), []byte(sig)) {
		return false, "bad_signature"
	}
	return true, ""
}

// SignStripe builds a Stripe-like header: t=...,v1=...
func SignStripe(secret, body string, ts int64) string {
	msg := fmt.Sprintf("%d.%s", ts, body)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(msg))
	return fmt.Sprintf("t=%d,v1=%s", ts, hex.EncodeToString(mac.Sum(nil)))
}

// VerifyStripe parses Stripe-Signature style header.
func VerifyStripe(secret, body, header string, now, maxSkewSec int64) (bool, string) {
	var ts int64
	var v1 string
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "t=") {
			n, err := strconv.ParseInt(strings.TrimPrefix(part, "t="), 10, 64)
			if err != nil {
				return false, "bad_timestamp"
			}
			ts = n
		}
		if strings.HasPrefix(part, "v1=") {
			v1 = strings.TrimPrefix(part, "v1=")
		}
	}
	if ts == 0 || v1 == "" {
		return false, "malformed_header"
	}
	return VerifyGeneric(secret, body, v1, ts, now, maxSkewSec)
}

func NowUnix() int64 { return time.Now().Unix() }

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
