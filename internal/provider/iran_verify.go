package provider

import (
	"encoding/json"
	"fmt"
)

// Iran verify_api family — OPTIONAL helpers.
// Pattern (Zarinpal/IDPay/NextPay-like): callback query params are NOT proof;
// merchant must call provider verify with authoritative amount before credit.

type IranCallback struct {
	Authority string `json:"authority,omitempty"`
	Status    string `json:"status,omitempty"` // OK | NOK
	OrderID   string `json:"order_id,omitempty"`
	TrackID   string `json:"track_id,omitempty"`
	Amount    int64  `json:"amount,omitempty"`
}

type IranVerifyRequest struct {
	MerchantID string `json:"merchant_id,omitempty"`
	Authority  string `json:"authority,omitempty"`
	Amount     int64  `json:"amount"`
	OrderID    string `json:"order_id,omitempty"`
}

type IranVerifyResult struct {
	OK     bool   `json:"ok"`
	Code   int    `json:"code"`
	RefID  string `json:"ref_id,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// ZarinpalVerifyURL production verify endpoint (documentation constant).
const ZarinpalVerifyURL = "https://payment.zarinpal.com/pg/v4/payment/verify.json"

// ParseIranCallbackJSON extracts callback-ish payload for scenario packs.
func ParseIranCallbackJSON(raw []byte) (IranCallback, error) {
	var c IranCallback
	if err := json.Unmarshal(raw, &c); err != nil {
		return IranCallback{}, err
	}
	return c, nil
}

// SimulateZarinpalVerify models verify.json decision without calling the network.
// code 100/101 = success (new / already verified); amount must match authoritative.
func SimulateZarinpalVerify(req IranVerifyRequest, authoritativeAmount int64, providerSaysPaid bool) IranVerifyResult {
	if req.Authority == "" {
		return IranVerifyResult{OK: false, Code: -1, Reason: "missing_authority"}
	}
	if req.Amount != authoritativeAmount {
		return IranVerifyResult{OK: false, Code: -2, Reason: "amount_mismatch"}
	}
	if !providerSaysPaid {
		return IranVerifyResult{OK: false, Code: -9, Reason: "not_paid"}
	}
	return IranVerifyResult{OK: true, Code: 100, RefID: "ref_" + req.Authority}
}

// SimulateIDPayVerify — same confirm-before-trust rule (optional dialect).
func SimulateIDPayVerify(req IranVerifyRequest, authoritativeAmount int64, providerSaysPaid bool) IranVerifyResult {
	r := SimulateZarinpalVerify(req, authoritativeAmount, providerSaysPaid)
	if r.Reason == "missing_authority" && req.OrderID != "" {
		// IDPay often keys by id/order_id; accept order_id as stand-in in sims
		req.Authority = req.OrderID
		return SimulateZarinpalVerify(req, authoritativeAmount, providerSaysPaid)
	}
	return r
}

// BuildZarinpalVerifyBody returns JSON body merchants should POST (never trust callback alone).
func BuildZarinpalVerifyBody(merchantID, authority string, amount int64) ([]byte, error) {
	if merchantID == "" || authority == "" || amount <= 0 {
		return nil, fmt.Errorf("merchant_id, authority, amount required")
	}
	return json.Marshal(IranVerifyRequest{MerchantID: merchantID, Authority: authority, Amount: amount})
}
