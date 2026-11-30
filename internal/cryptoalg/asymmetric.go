package cryptoalg

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
)

// Ed25519Sign signs message with a 32-byte seed or 64-byte private key (hex or raw).
func Ed25519Sign(keyMaterial, message string) (string, error) {
	priv, err := parseEd25519Private(keyMaterial)
	if err != nil {
		return "", err
	}
	sig := ed25519.Sign(priv, []byte(message))
	return hex.EncodeToString(sig), nil
}

func Ed25519Verify(pubMaterial, message, sigHex string) (bool, string) {
	pub, err := parseEd25519Public(pubMaterial)
	if err != nil {
		return false, err.Error()
	}
	sig, err := hex.DecodeString(sigHex)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return false, "bad_ed25519_sig"
	}
	if !ed25519.Verify(pub, []byte(message), sig) {
		return false, "ed25519_mismatch"
	}
	return true, ""
}

func parseEd25519Private(s string) (ed25519.PrivateKey, error) {
	raw, err := decodeKeyBytes(s)
	if err != nil {
		return nil, err
	}
	switch len(raw) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(raw), nil
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(raw), nil
	default:
		return nil, fmt.Errorf("ed25519 private/seed must be 32 or 64 bytes")
	}
}

func parseEd25519Public(s string) (ed25519.PublicKey, error) {
	// Explicit public: "pub:" + hex (SeedSize == PublicKeySize == 32, so we cannot guess).
	if len(s) >= 4 && (s[:4] == "pub:" || s[:4] == "PUB:") {
		b, err := decodeKeyBytes(s[4:])
		if err != nil || len(b) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("ed25519 pub: value must be 32 bytes")
		}
		return ed25519.PublicKey(b), nil
	}
	raw, err := decodeKeyBytes(s)
	if err != nil {
		return nil, err
	}
	switch len(raw) {
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(raw).Public().(ed25519.PublicKey), nil
	case ed25519.SeedSize:
		// Same --key seed used for Sign → derive public
		return ed25519.NewKeyFromSeed(raw).Public().(ed25519.PublicKey), nil
	default:
		return nil, fmt.Errorf("ed25519 key must be 32-byte seed, 64-byte private, or pub:<32-byte-hex>")
	}
}

func decodeKeyBytes(s string) ([]byte, error) {
	if b, err := hex.DecodeString(s); err == nil {
		return b, nil
	}
	return []byte(s), nil
}

// RSASignSHA256 signs with PKCS#1 v1.5 using a PEM private key file or blob.
func RSASignSHA256(pemPathOrBlob, message string) (string, error) {
	priv, err := loadRSAPrivate(pemPathOrBlob)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(message))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sig), nil
}

func RSAVerifySHA256(pemPathOrBlob, message, sigHex string) (bool, string) {
	pub, err := loadRSAPublic(pemPathOrBlob)
	if err != nil {
		return false, err.Error()
	}
	sig, err := hex.DecodeString(sigHex)
	if err != nil {
		return false, "bad_rsa_sig_hex"
	}
	sum := sha256.Sum256([]byte(message))
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig); err != nil {
		return false, "rsa_sha256_mismatch"
	}
	return true, ""
}

func loadPEMBytes(pathOrBlob string) ([]byte, error) {
	if b, err := os.ReadFile(pathOrBlob); err == nil {
		return b, nil
	}
	return []byte(pathOrBlob), nil
}

func loadRSAPrivate(pathOrBlob string) (*rsa.PrivateKey, error) {
	raw, err := loadPEMBytes(pathOrBlob)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("no PEM block in RSA private key")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("PEM is not RSA private key")
	}
	return rk, nil
}

func loadRSAPublic(pathOrBlob string) (*rsa.PublicKey, error) {
	raw, err := loadPEMBytes(pathOrBlob)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("no PEM block in RSA public/cert")
	}
	switch block.Type {
	case "CERTIFICATE":
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, err
		}
		pub, ok := cert.PublicKey.(*rsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("cert is not RSA")
		}
		return pub, nil
	case "PUBLIC KEY":
		k, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		pub, ok := k.(*rsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("not RSA public key")
		}
		return pub, nil
	case "RSA PUBLIC KEY":
		return x509.ParsePKCS1PublicKey(block.Bytes)
	default:
		// try PKIX anyway
		k, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err == nil {
			if pub, ok := k.(*rsa.PublicKey); ok {
				return pub, nil
			}
		}
		return nil, fmt.Errorf("unsupported PEM type %q for RSA public", block.Type)
	}
}
