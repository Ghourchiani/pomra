package provider

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"strings"
)

// Binance Pay helpers — OPTIONAL.
// API request signing (docs): payload = timestamp + "\n" + nonce + "\n" + body + "\n"
// signature = upper-hex HMAC-SHA512(secret, payload)
// Webhook notifications may use RSA against certificates API; message layout for that path:
//
//	timestamp + "\n" + nonce + "\n" + body + "\n"
//
// Full RSA verify needs merchant-supplied cert — we expose the canonical payload only.

func BinancePayPayload(timestamp, nonce, body string) string {
	return timestamp + "\n" + nonce + "\n" + body + "\n"
}

func SignBinancePayHMAC(secret, timestamp, nonce, body string) string {
	payload := BinancePayPayload(timestamp, nonce, body)
	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write([]byte(payload))
	return strings.ToUpper(hex.EncodeToString(mac.Sum(nil)))
}

func VerifyBinancePayHMAC(secret, timestamp, nonce, body, sig string) (bool, string) {
	want := SignBinancePayHMAC(secret, timestamp, nonce, body)
	if !hmac.Equal([]byte(want), []byte(strings.ToUpper(strings.TrimSpace(sig)))) {
		return false, "bad_signature"
	}
	return true, ""
}

func BinancePayHeaders() []string {
	return []string{
		"BinancePay-Timestamp",
		"BinancePay-Nonce",
		"BinancePay-Certificate-SN",
		"BinancePay-Signature",
	}
}
