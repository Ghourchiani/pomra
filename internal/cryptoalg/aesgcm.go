package cryptoalg

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
)

// EncryptAES256GCM returns base64(nonce || ciphertext||tag).
// keyMaterial: 32 raw bytes, or 64 hex chars; with allowWeak, any string is SHA-256-stretched (demos only).
func EncryptAES256GCM(keyMaterial, plaintext string, allowWeak bool) (string, error) {
	key, err := aesKey(keyMaterial, allowWeak)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	out := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

func DecryptAES256GCM(keyMaterial, b64 string, allowWeak bool) (string, error) {
	key, err := aesKey(keyMaterial, allowWeak)
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", fmt.Errorf("bad_base64_envelope")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", fmt.Errorf("envelope_too_short")
	}
	nonce, ct := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt_failed")
	}
	return string(pt), nil
}

func aesKey(material string, allowWeak bool) ([]byte, error) {
	if b, err := hex.DecodeString(material); err == nil && len(b) == 32 {
		return b, nil
	}
	if len(material) == 32 {
		return []byte(material), nil
	}
	if allowWeak {
		sum := sha256.Sum256([]byte(material))
		out := make([]byte, 32)
		copy(out, sum[:])
		return out, nil
	}
	return nil, fmt.Errorf("aes-256-gcm key must be 32 bytes or 64 hex chars (or --allow-weak-key for demos)")
}
