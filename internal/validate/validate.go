package validate

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Validation & security guards for Pomra inputs.
// Optional adapters still opt-in; unsafe inputs fail closed.

var (
	reRef      = regexp.MustCompile(`^[A-Za-z0-9_.:@/-]{1,128}$`)
	reCurrency = regexp.MustCompile(`^[A-Z]{3}$`)
	reHex      = regexp.MustCompile(`^[0-9a-fA-F]+$`)
	reProvider = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	reHostPort = regexp.MustCompile(`^[A-Za-z0-9.-]{1,253}(:\d{1,5})?$`)
)

var allowedScenarios = map[string]struct{}{
	"forged": {}, "replay_after_success": {}, "duplicate_initial": {},
	"concurrent": {}, "amount_tamper": {},
	"verify_api_skip": {}, "verify_api_ok": {},
	"owasp_missing_sig": {}, "owasp_replay": {}, "owasp_idempotency": {}, "owasp_amount": {},
}

var allowedPaymentStates = map[string]struct{}{"pending": {}, "credited": {}}

const (
	MaxBodyBytes     = 1 << 20 // 1 MiB
	MaxWorkers       = 256
	MaxRepeat        = 500
	MaxCreditsExpect = 10_000
	MaxWaitMS        = 120_000
)

// SchemeMode locks URL schemes for live targets (webhook/witness/api/alert).
// Empty or "any" = http and https (default). "https" / "http" = that scheme only.
type SchemeMode string

const (
	SchemeAny   SchemeMode = "any"
	SchemeHTTPS SchemeMode = "https"
	SchemeHTTP  SchemeMode = "http"
)

type URLPolicy struct {
	AllowLoopback bool       // 127.0.0.1 / ::1 — local mock-sut
	AllowPrivate  bool       // RFC1918 — default false for production live scans
	Scheme        SchemeMode // any | https | http — default any
}

func DefaultURLPolicy() URLPolicy {
	return URLPolicy{AllowLoopback: true, AllowPrivate: false, Scheme: SchemeAny}
}

func ParseSchemeMode(s string) (SchemeMode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "any", "both", "*":
		return SchemeAny, nil
	case "https", "https-only", "tls":
		return SchemeHTTPS, nil
	case "http", "http-only", "cleartext":
		return SchemeHTTP, nil
	default:
		return "", fmt.Errorf("validate: url-scheme must be any|https|http (got %q)", s)
	}
}

func Scenario(id string) error {
	if id == "" {
		return fmt.Errorf("validate: scenario required")
	}
	if _, ok := allowedScenarios[id]; !ok {
		return fmt.Errorf("validate: unknown scenario %q", id)
	}
	return nil
}

func ProviderID(id string) error {
	if !reProvider.MatchString(id) {
		return fmt.Errorf("validate: provider must match %s", reProvider.String())
	}
	return nil
}

func Ref(name, v string) error {
	if strings.TrimSpace(v) == "" {
		return fmt.Errorf("validate: %s required", name)
	}
	if !utf8.ValidString(v) {
		return fmt.Errorf("validate: %s not valid utf-8", name)
	}
	if !reRef.MatchString(v) {
		return fmt.Errorf("validate: %s has illegal characters or length (1–128: alnum _ . : @ / -)", name)
	}
	if strings.Contains(v, "..") {
		return fmt.Errorf("validate: %s must not contain '..'", name)
	}
	return nil
}

func Currency(c string) error {
	if c == "" {
		return nil
	}
	if !reCurrency.MatchString(c) {
		return fmt.Errorf("validate: currency must be ISO-like 3-letter uppercase (got %q)", c)
	}
	return nil
}

func Amount(name string, n int64) error {
	if n < 0 {
		return fmt.Errorf("validate: %s must be >= 0", name)
	}
	if n > 1_000_000_000_000 {
		return fmt.Errorf("validate: %s unreasonably large", name)
	}
	return nil
}

func Stimulus(repeat, workers int) error {
	if repeat < 1 || repeat > MaxRepeat {
		return fmt.Errorf("validate: stimulus.repeat out of range 1..%d", MaxRepeat)
	}
	if workers < 1 || workers > MaxWorkers {
		return fmt.Errorf("validate: stimulus.workers out of range 1..%d", MaxWorkers)
	}
	if repeat*workers > MaxRepeat*MaxWorkers/4 {
		return fmt.Errorf("validate: stimulus fan-out too large (DoS guard)")
	}
	return nil
}

func Observe(poll, maxWait, stable int) error {
	if poll < 1 || poll > 60_000 {
		return fmt.Errorf("validate: observe.poll_interval_ms out of range")
	}
	if maxWait < poll || maxWait > MaxWaitMS {
		return fmt.Errorf("validate: observe.max_wait_ms out of range")
	}
	if stable < 1 || stable > 50 {
		return fmt.Errorf("validate: observe.stable_required_reads out of range")
	}
	return nil
}

func PaymentState(s string) error {
	if _, ok := allowedPaymentStates[s]; !ok {
		return fmt.Errorf("validate: payment_state must be pending|credited")
	}
	return nil
}

func HexSignature(sig string) error {
	if sig == "" {
		return fmt.Errorf("validate: signature required")
	}
	// Stripe / Standard Webhooks headers are not pure hex — allow those prefixes.
	if strings.HasPrefix(sig, "t=") || strings.HasPrefix(sig, "v1,") {
		if len(sig) > 4096 {
			return fmt.Errorf("validate: signature too long")
		}
		return nil
	}
	if len(sig)%2 != 0 || !reHex.MatchString(sig) {
		return fmt.Errorf("validate: generic signature must be even-length hex")
	}
	if len(sig) > 512 {
		return fmt.Errorf("validate: signature too long")
	}
	return nil
}

func Secret(secret string, allowWeak bool) error {
	if secret == "" {
		return fmt.Errorf("validate: secret required")
	}
	if len(secret) < 8 && !allowWeak {
		return fmt.Errorf("validate: secret too short (min 8); pass --allow-weak-secret for fixtures")
	}
	if len(secret) > 4096 {
		return fmt.Errorf("validate: secret too long")
	}
	return nil
}

func BodySize(n int) error {
	if n <= 0 {
		return fmt.Errorf("validate: body empty")
	}
	if n > MaxBodyBytes {
		return fmt.Errorf("validate: body exceeds %d bytes", MaxBodyBytes)
	}
	return nil
}

// HTTPURL validates witness/webhook/alert URLs against SSRF-ish abuse.
func HTTPURL(raw string, pol URLPolicy) error {
	if raw == "" {
		return fmt.Errorf("validate: url required")
	}
	if len(raw) > 2048 {
		return fmt.Errorf("validate: url too long")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("validate: bad url: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("validate: url scheme must be http or https (got %q)", u.Scheme)
	}
	mode := pol.Scheme
	if mode == "" {
		mode = SchemeAny
	}
	switch mode {
	case SchemeAny:
		// both ok
	case SchemeHTTPS:
		if scheme != "https" {
			return fmt.Errorf("validate: policy requires https (got %s)", scheme)
		}
	case SchemeHTTP:
		if scheme != "http" {
			return fmt.Errorf("validate: policy requires http (got %s)", scheme)
		}
	default:
		return fmt.Errorf("validate: unknown scheme policy %q", mode)
	}
	if u.Host == "" {
		return fmt.Errorf("validate: url host required")
	}
	if u.User != nil {
		return fmt.Errorf("validate: url must not embed credentials")
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("validate: url hostname required")
	}
	lower := strings.ToLower(host)
	if lower == "metadata.google.internal" || lower == "metadata" || strings.HasSuffix(lower, ".internal") && strings.Contains(lower, "metadata") {
		return fmt.Errorf("validate: metadata hosts blocked")
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsMulticast() || ip.IsUnspecified() {
			return fmt.Errorf("validate: forbidden ip %s", ip)
		}
		if isLinkLocal(ip) || ip.String() == "169.254.169.254" {
			return fmt.Errorf("validate: link-local / cloud-metadata ip blocked")
		}
		if ip.IsLoopback() && !pol.AllowLoopback {
			return fmt.Errorf("validate: loopback blocked by policy")
		}
		if isPrivate(ip) && !pol.AllowPrivate && !ip.IsLoopback() {
			return fmt.Errorf("validate: private ip blocked (set allow_private for lab networks)")
		}
	}
	return nil
}

func RedisAddr(addr string) error {
	if !reHostPort.MatchString(addr) {
		return fmt.Errorf("validate: redis addr must be host:port")
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		// allow host without port? require port
		return fmt.Errorf("validate: redis addr must be host:port")
	}
	if host == "" || port == "" {
		return fmt.Errorf("validate: redis addr incomplete")
	}
	return nil
}

func isPrivate(ip net.IP) bool {
	if ip4 := ip.To4(); ip4 != nil {
		return ip4[0] == 10 ||
			(ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31) ||
			(ip4[0] == 192 && ip4[1] == 168)
	}
	return false
}

func isLinkLocal(ip net.IP) bool {
	if ip4 := ip.To4(); ip4 != nil {
		return ip4[0] == 169 && ip4[1] == 254
	}
	return ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}
