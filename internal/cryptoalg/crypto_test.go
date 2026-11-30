package cryptoalg

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"testing"
)

func TestNoneMandatory(t *testing.T) {
	if !AssertNoneMandatory() {
		t.Fatal("crypto alg marked mandatory")
	}
	if _, err := Get("hmac-sha256"); err != nil {
		t.Fatal(err)
	}
	if _, err := Get("nope"); err == nil {
		t.Fatal("expected error")
	}
}

func TestHMACRoundtrip(t *testing.T) {
	for _, alg := range []string{"hmac-sha256", "hmac-sha512", "hmac-sha1"} {
		sig, err := HMACSign(alg, "sec", "msg")
		if err != nil {
			t.Fatal(err)
		}
		ok, reason := HMACVerify(alg, "sec", "msg", sig)
		if !ok {
			t.Fatalf("%s: %s", alg, reason)
		}
		ok, _ = HMACVerify(alg, "sec", "msg", "00")
		if ok {
			t.Fatalf("%s accepted bad sig", alg)
		}
	}
}

func TestEd25519Roundtrip(t *testing.T) {
	seed := make([]byte, 32)
	_, _ = rand.Read(seed)
	hexSeed := hex.EncodeToString(seed)
	sig, err := Ed25519Sign(hexSeed, "hello")
	if err != nil {
		t.Fatal(err)
	}
	ok, reason := Ed25519Verify(hexSeed, "hello", sig)
	if !ok {
		t.Fatal(reason)
	}
	ok, _ = Ed25519Verify(hexSeed, "hello!", sig)
	if ok {
		t.Fatal("tamper accepted")
	}
}

func TestRSARoundtrip(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})

	sig, err := RSASignSHA256(string(privPEM), "pay-1")
	if err != nil {
		t.Fatal(err)
	}
	ok, reason := RSAVerifySHA256(string(pubPEM), "pay-1", sig)
	if !ok {
		t.Fatal(reason)
	}
}

func TestAESGCMRoundtrip(t *testing.T) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	key := hex.EncodeToString(raw)

	env, err := EncryptAES256GCM(key, `{"payment_ref":"p1"}`, false)
	if err != nil {
		t.Fatal(err)
	}
	pt, err := DecryptAES256GCM(key, env, false)
	if err != nil || pt != `{"payment_ref":"p1"}` {
		t.Fatalf("pt=%q err=%v", pt, err)
	}
	_, err = EncryptAES256GCM("short", "x", false)
	if err == nil {
		t.Fatal("expected weak key reject")
	}
	env2, err := EncryptAES256GCM("short-demo", "x", true)
	if err != nil {
		t.Fatal(err)
	}
	pt2, err := DecryptAES256GCM("short-demo", env2, true)
	if err != nil || pt2 != "x" {
		t.Fatal(err)
	}
}

func TestOpsNoneEncrypt(t *testing.T) {
	out, err := Encrypt("none", "", "plain", false)
	if err != nil || out != "plain" {
		t.Fatalf("%q %v", out, err)
	}
}
