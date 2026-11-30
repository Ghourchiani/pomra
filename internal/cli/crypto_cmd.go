package cli

import (
	"fmt"
	"os"

	"github.com/BTF-Kabir-2020/pomra/internal/cryptoalg"
	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

func cmdCrypto(args []string) int {
	if len(args) < 1 || args[0] == "list" || args[0] == "ls" {
		for _, a := range cryptoalg.All() {
			fmt.Printf("%-14s  %-8s  mandatory=%v  %s\n", a.ID, a.Kind, a.Mandatory, a.Description)
			if a.EnableHint != "" {
				fmt.Printf("                 hint: %s\n", a.EnableHint)
			}
		}
		fmt.Fprintln(os.Stderr, "All algorithms optional — plaintext + no encryption is valid.")
		return 0
	}
	switch args[0] {
	case "encrypt":
		return cmdEncrypt(args[1:])
	case "decrypt":
		return cmdDecrypt(args[1:])
	default:
		fmt.Fprintln(os.Stderr, "usage: pomra crypto list | encrypt | decrypt")
		return 1
	}
}

func cmdEncrypt(args []string) int {
	f := parseFlags(args)
	alg := defaultStr(f["alg"], "aes-256-gcm")
	key, body := f["key"], f["body"]
	if body == "" {
		fmt.Fprintln(os.Stderr, "encrypt requires --body (and usually --key)")
		return 1
	}
	if err := validate.BodySize(len(body)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	allowWeak := f["allow-weak-key"] == "true"
	out, err := cryptoalg.Encrypt(alg, key, body, allowWeak)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(out)
	return 0
}

func cmdDecrypt(args []string) int {
	f := parseFlags(args)
	alg := defaultStr(f["alg"], "aes-256-gcm")
	key, body := f["key"], f["body"]
	if body == "" {
		fmt.Fprintln(os.Stderr, "decrypt requires --body envelope")
		return 1
	}
	allowWeak := f["allow-weak-key"] == "true"
	out, err := cryptoalg.Decrypt(alg, key, body, allowWeak)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(out)
	return 0
}

// signWithAlg handles --alg path (provider dialects remain default when --alg omitted).
func signWithAlg(f map[string]string) (string, int) {
	alg := f["alg"]
	body := f["body"]
	if body == "" {
		fmt.Fprintln(os.Stderr, "sign --alg requires --body")
		return "", 1
	}
	if err := validate.BodySize(len(body)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return "", 1
	}
	msg := body
	if f["message"] != "" {
		msg = f["message"]
	}
	// generic dialect message shape when --ts provided with hmac
	if ts := f["ts"]; ts != "" && (alg == "hmac-sha256" || alg == "hmac-sha512" || alg == "hmac-sha1") && f["raw"] != "true" {
		msg = ts + "." + body
	}
	sig, err := cryptoalg.Sign(cryptoalg.SignOpts{
		Alg:         alg,
		Secret:      f["secret"],
		Key:         f["key"],
		PEM:         f["pem"],
		Message:     msg,
		AllowLegacy: f["allow-legacy"] == "true",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return "", 1
	}
	return sig, 0
}

func verifyWithAlg(f map[string]string) int {
	alg, body, sig := f["alg"], f["body"], f["sig"]
	if body == "" || sig == "" {
		fmt.Fprintln(os.Stderr, "verify --alg requires --body --sig")
		return 1
	}
	msg := body
	if f["message"] != "" {
		msg = f["message"]
	}
	if ts := f["ts"]; ts != "" && (alg == "hmac-sha256" || alg == "hmac-sha512" || alg == "hmac-sha1") && f["raw"] != "true" {
		msg = ts + "." + body
	}
	ok, reason := cryptoalg.Verify(cryptoalg.SignOpts{
		Alg:         alg,
		Secret:      f["secret"],
		Key:         f["key"],
		PEM:         f["pem"],
		Message:     msg,
		AllowLegacy: f["allow-legacy"] == "true",
	}, sig)
	if !ok {
		fmt.Printf("INVALID %s\n", reason)
		return 2
	}
	fmt.Println("VALID")
	return 0
}
