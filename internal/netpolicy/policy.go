// Package netpolicy — optional allow/deny/ignore lists and scheme locks for live targets.
// Empty allowlist = all hosts permitted (subject to SSRF + deny/ignore).
// Nothing here is mandatory.
package netpolicy

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// Decision after evaluating a target URL.
type Decision string

const (
	Allow  Decision = "allow"
	Deny   Decision = "deny"   // ban/block
	Ignore Decision = "ignore" // skip scan (INCONCLUSIVE)
)

// Policy is the editable target policy (whitelist / blacklist / ignore + scheme).
type Policy struct {
	Scheme        validate.SchemeMode `json:"url_scheme"` // any|https|http
	AllowPrivate  bool                `json:"allow_private"`
	AllowLoopback bool                `json:"allow_loopback"`
	AllowHosts    []string            `json:"allow_hosts"`  // whitelist; empty = open
	DenyHosts     []string            `json:"deny_hosts"`   // blacklist / ban
	IgnoreHosts   []string            `json:"ignore_hosts"` // skip
	TLSInsecure   bool                `json:"tls_insecure"`
	TLSCAFile     string              `json:"tls_ca_file,omitempty"`
	UpdatedAt     string              `json:"updated_at,omitempty"`
}

func Default() Policy {
	return Policy{
		Scheme:        validate.SchemeAny,
		AllowPrivate:  false,
		AllowLoopback: true,
	}
}

// URLPolicy projects into validate.URLPolicy (SSRF + scheme).
func (p Policy) URLPolicy() validate.URLPolicy {
	sch := p.Scheme
	if sch == "" {
		sch = validate.SchemeAny
	}
	return validate.URLPolicy{
		AllowLoopback: p.AllowLoopback,
		AllowPrivate:  p.AllowPrivate,
		Scheme:        sch,
	}
}

// Evaluate host lists. Call after validate.HTTPURL (SSRF).
func (p Policy) Evaluate(rawURL string) (Decision, string) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		return Deny, "bad_url"
	}
	host := strings.ToLower(u.Hostname())

	if matchHost(host, p.DenyHosts) {
		return Deny, "denied_by_denylist"
	}
	if matchHost(host, p.IgnoreHosts) {
		return Ignore, "ignored_by_ignorelist"
	}
	if len(p.AllowHosts) > 0 && !matchHost(host, p.AllowHosts) {
		return Deny, "not_on_allowlist"
	}
	return Allow, "ok"
}

func matchHost(host string, patterns []string) bool {
	for _, pat := range patterns {
		pat = strings.ToLower(strings.TrimSpace(pat))
		if pat == "" {
			continue
		}
		if pat == host {
			return true
		}
		// *.example.com
		if strings.HasPrefix(pat, "*.") {
			suf := pat[1:] // .example.com
			if strings.HasSuffix(host, suf) || host == strings.TrimPrefix(pat, "*.") {
				return true
			}
		}
		// CIDR
		if strings.Contains(pat, "/") {
			_, n, err := net.ParseCIDR(pat)
			if err == nil {
				if ip := net.ParseIP(host); ip != nil && n.Contains(ip) {
					return true
				}
			}
		}
	}
	return false
}

// --- persistence (optional local file) ---

var (
	mu       sync.Mutex
	memCache *Policy
)

func DefaultPath() string {
	if v := os.Getenv("POMRA_POLICY_FILE"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ".pomra/policy.json"
	}
	return filepath.Join(home, ".pomra", "policy.json")
}

func Load(path string) (Policy, error) {
	if path == "" {
		path = DefaultPath()
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return Policy{}, err
	}
	p := Default()
	if err := json.Unmarshal(raw, &p); err != nil {
		return Policy{}, err
	}
	if p.Scheme == "" {
		p.Scheme = validate.SchemeAny
	}
	return p, nil
}

func Save(path string, p Policy) error {
	if path == "" {
		path = DefaultPath()
	}
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	mu.Lock()
	memCache = &p
	mu.Unlock()
	return os.WriteFile(path, raw, 0o644)
}

func addUnique(list []string, host string) []string {
	host = strings.ToLower(strings.TrimSpace(host))
	for _, h := range list {
		if strings.EqualFold(h, host) {
			return list
		}
	}
	return append(list, host)
}

func removeHost(list []string, host string) []string {
	host = strings.ToLower(strings.TrimSpace(host))
	out := list[:0]
	for _, h := range list {
		if !strings.EqualFold(h, host) {
			out = append(out, h)
		}
	}
	return out
}

func (p *Policy) AllowAdd(host string) { p.AllowHosts = addUnique(p.AllowHosts, host) }
func (p *Policy) DenyAdd(host string)  { p.DenyHosts = addUnique(p.DenyHosts, host) }
func (p *Policy) IgnoreAdd(host string) {
	p.IgnoreHosts = addUnique(p.IgnoreHosts, host)
}

// Unlock removes a host from the denylist (ban lift).
func (p *Policy) Unlock(host string) { p.DenyHosts = removeHost(p.DenyHosts, host) }

func (p *Policy) Remove(list, host string) error {
	switch strings.ToLower(list) {
	case "allow", "allowlist", "whitelist":
		p.AllowHosts = removeHost(p.AllowHosts, host)
	case "deny", "denylist", "blacklist", "ban", "block":
		p.DenyHosts = removeHost(p.DenyHosts, host)
	case "ignore", "ignorelist":
		p.IgnoreHosts = removeHost(p.IgnoreHosts, host)
	default:
		return fmt.Errorf("unknown list %q (allow|deny|ignore)", list)
	}
	return nil
}

// MergeFlags overlays CLI one-shot lists onto a loaded policy (does not persist).
func (p Policy) MergeFlags(allow, deny, ignore []string, scheme string, allowPrivate bool) (Policy, error) {
	for _, h := range allow {
		p.AllowAdd(h)
	}
	for _, h := range deny {
		p.DenyAdd(h)
	}
	for _, h := range ignore {
		p.IgnoreAdd(h)
	}
	if scheme != "" {
		m, err := validate.ParseSchemeMode(scheme)
		if err != nil {
			return p, err
		}
		p.Scheme = m
	}
	if allowPrivate {
		p.AllowPrivate = true
	}
	return p, nil
}

func SplitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
