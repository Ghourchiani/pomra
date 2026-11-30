package cryptoalg

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
)

func hmacHex(h func() hash.Hash, secret, message string) string {
	mac := hmac.New(h, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

func HMACSign(alg, secret, message string) (string, error) {
	switch alg {
	case "hmac-sha256":
		return hmacHex(sha256.New, secret, message), nil
	case "hmac-sha512":
		return hmacHex(sha512.New, secret, message), nil
	case "hmac-sha1":
		return hmacHex(sha1.New, secret, message), nil
	default:
		return "", fmt.Errorf("not an HMAC alg: %s", alg)
	}
}

func HMACVerify(alg, secret, message, sigHex string) (bool, string) {
	want, err := HMACSign(alg, secret, message)
	if err != nil {
		return false, err.Error()
	}
	if !hmac.Equal([]byte(want), []byte(normalizeHex(sigHex))) {
		return false, "hmac_mismatch"
	}
	return true, ""
}

func normalizeHex(s string) string {
	// allow uppercase from some PSPs
	b, err := hex.DecodeString(s)
	if err != nil {
		return s
	}
	return hex.EncodeToString(b)
}
