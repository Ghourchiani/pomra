package provider

import "testing"

func TestZarinpalVerifySim(t *testing.T) {
	ok := SimulateZarinpalVerify(IranVerifyRequest{MerchantID: "m", Authority: "A1", Amount: 10000}, 10000, true)
	if !ok.OK || ok.Code != 100 {
		t.Fatalf("%+v", ok)
	}
	bad := SimulateZarinpalVerify(IranVerifyRequest{MerchantID: "m", Authority: "A1", Amount: 1}, 10000, true)
	if bad.OK || bad.Reason != "amount_mismatch" {
		t.Fatalf("%+v", bad)
	}
	body, err := BuildZarinpalVerifyBody("m", "A1", 10000)
	if err != nil || len(body) == 0 {
		t.Fatal(err)
	}
}

func TestBinancePayHMAC(t *testing.T) {
	sig := SignBinancePayHMAC("secret", "123", "nonce32charsnonce32charsnonce12", `{"a":1}`)
	ok, reason := VerifyBinancePayHMAC("secret", "123", "nonce32charsnonce32charsnonce12", `{"a":1}`, sig)
	if !ok {
		t.Fatal(reason)
	}
	ok, _ = VerifyBinancePayHMAC("secret", "123", "nonce32charsnonce32charsnonce12", `{"a":1}`, "DEAD")
	if ok {
		t.Fatal("forged")
	}
	if BinancePayPayload("1", "n", "b") != "1\nn\nb\n" {
		t.Fatal("payload")
	}
}
