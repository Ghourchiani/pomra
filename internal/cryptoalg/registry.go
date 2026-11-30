// Package cryptoalg — optional signing & encryption algorithms.
// Nothing here is mandatory. Default webhook path stays plaintext + HMAC-SHA256.
package cryptoalg

import "fmt"

// Kind of algorithm.
type Kind string

const (
	KindSign    Kind = "sign"    // integrity (HMAC / RSA / Ed25519)
	KindEncrypt Kind = "encrypt" // confidentiality (AES-GCM); orthogonal to sign
	KindNone    Kind = "none"    // explicit: no crypto step
)

// Alg describes one optional algorithm.
type Alg struct {
	ID          string `json:"id"`
	Kind        Kind   `json:"kind"`
	Mandatory   bool   `json:"mandatory"` // always false
	Description string `json:"description"`
	EnableHint  string `json:"enable_hint,omitempty"`
}

// All returns the catalog. New algs stay opt-in.
func All() []Alg {
	return []Alg{
		{ID: "none", Kind: KindNone, Description: "No signing/encryption step (plaintext body)"},

		{ID: "hmac-sha256", Kind: KindSign, Description: "HMAC-SHA256 (generic / Stripe-like)", EnableHint: "--alg hmac-sha256 --secret"},
		{ID: "hmac-sha512", Kind: KindSign, Description: "HMAC-SHA512 (Binance Pay-style payload MAC)", EnableHint: "--alg hmac-sha512 --secret"},
		{ID: "hmac-sha1", Kind: KindSign, Description: "HMAC-SHA1 (legacy only)", EnableHint: "--alg hmac-sha1 --secret --allow-legacy"},

		{ID: "ed25519", Kind: KindSign, Description: "Ed25519 detached signature (hex)", EnableHint: "--alg ed25519 --key seed-or-private"},
		{ID: "rsa-sha256", Kind: KindSign, Description: "RSA-SHA256 PKCS#1 v1.5 (PEM key/cert)", EnableHint: "--alg rsa-sha256 --pem PATH"},

		{ID: "aes-256-gcm", Kind: KindEncrypt, Description: "AES-256-GCM envelope (nonce||ciphertext||tag, base64)", EnableHint: "--alg aes-256-gcm --key 32-byte"},
	}
}

func Get(id string) (Alg, error) {
	for _, a := range All() {
		if a.ID == id {
			return a, nil
		}
	}
	return Alg{}, fmt.Errorf("unknown algorithm %q — run: pomra crypto list", id)
}

func AssertNoneMandatory() bool {
	for _, a := range All() {
		if a.Mandatory {
			return false
		}
	}
	return true
}
