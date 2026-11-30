package cryptoalg

import (
	"fmt"
	"strings"
)

// SignOpts for integrity algorithms.
type SignOpts struct {
	Alg         string
	Secret      string // HMAC
	Key         string // Ed25519 seed/private hex
	PEM         string // RSA private PEM path/blob (sign) or public/cert (verify)
	Message     string
	AllowLegacy bool // hmac-sha1
}

func Sign(o SignOpts) (string, error) {
	alg := strings.ToLower(strings.TrimSpace(o.Alg))
	if alg == "" || alg == "none" {
		return "", fmt.Errorf("alg none — nothing to sign")
	}
	switch alg {
	case "hmac-sha256", "hmac-sha512":
		if o.Secret == "" {
			return "", fmt.Errorf("HMAC requires --secret")
		}
		return HMACSign(alg, o.Secret, o.Message)
	case "hmac-sha1":
		if !o.AllowLegacy {
			return "", fmt.Errorf("hmac-sha1 is legacy — pass --allow-legacy")
		}
		if o.Secret == "" {
			return "", fmt.Errorf("HMAC requires --secret")
		}
		return HMACSign(alg, o.Secret, o.Message)
	case "ed25519":
		if o.Key == "" {
			return "", fmt.Errorf("ed25519 requires --key (32-byte seed hex)")
		}
		return Ed25519Sign(o.Key, o.Message)
	case "rsa-sha256":
		if o.PEM == "" {
			return "", fmt.Errorf("rsa-sha256 requires --pem PATH")
		}
		return RSASignSHA256(o.PEM, o.Message)
	default:
		return "", fmt.Errorf("cannot sign with alg %q", alg)
	}
}

func Verify(o SignOpts, sig string) (bool, string) {
	alg := strings.ToLower(strings.TrimSpace(o.Alg))
	if alg == "" || alg == "none" {
		return true, "no_sig_required"
	}
	switch alg {
	case "hmac-sha256", "hmac-sha512":
		return HMACVerify(alg, o.Secret, o.Message, sig)
	case "hmac-sha1":
		if !o.AllowLegacy {
			return false, "hmac-sha1_requires_allow_legacy"
		}
		return HMACVerify(alg, o.Secret, o.Message, sig)
	case "ed25519":
		pub := o.Key
		if pub == "" {
			pub = o.PEM // allow --pem as pub hex file contents via Key preferred
		}
		return Ed25519Verify(pub, o.Message, sig)
	case "rsa-sha256":
		return RSAVerifySHA256(o.PEM, o.Message, sig)
	default:
		return false, "unknown_alg"
	}
}

// Envelope: optional encrypt after/before sign is caller's choice.
func Encrypt(alg, key, plaintext string, allowWeak bool) (string, error) {
	switch strings.ToLower(alg) {
	case "", "none":
		return plaintext, nil
	case "aes-256-gcm":
		return EncryptAES256GCM(key, plaintext, allowWeak)
	default:
		return "", fmt.Errorf("cannot encrypt with alg %q", alg)
	}
}

func Decrypt(alg, key, envelope string, allowWeak bool) (string, error) {
	switch strings.ToLower(alg) {
	case "", "none":
		return envelope, nil
	case "aes-256-gcm":
		return DecryptAES256GCM(key, envelope, allowWeak)
	default:
		return "", fmt.Errorf("cannot decrypt with alg %q", alg)
	}
}
