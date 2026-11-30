package witness

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// RedisObserve reads a JSON witness document from a Redis STRING key via RESP GET.
// Key template may include {provider} {merchant_ref} {payment_ref}.
// No Redis client dependency; optional adapter only.
type RedisObserve struct {
	Addr    string // host:port
	KeyTmpl string // e.g. pomra:{merchant_ref}:{payment_ref}
	Password string
	DB      int
}

func (r *RedisObserve) Name() string { return "redis_observe" }

func (r *RedisObserve) Caps() evidence.Capabilities {
	return evidence.Capabilities{CreditsByRef: true, CreditAmounts: true, PaymentStatus: true, Completion: true, ReadOnly: true}
}

func (r *RedisObserve) Snapshot(s evidence.Subject) (evidence.Snapshot, error) {
	if r.Addr == "" || r.KeyTmpl == "" {
		return evidence.Snapshot{ScopeOK: false, Source: "redis_observe"}, fmt.Errorf("redis_observe optional: set addr+key_tmpl to enable")
	}
	if err := validate.RedisAddr(r.Addr); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "redis_observe"}, err
	}
	if strings.Contains(r.KeyTmpl, "..") || len(r.KeyTmpl) > 512 {
		return evidence.Snapshot{ScopeOK: false, Source: "redis_observe"}, fmt.Errorf("redis key_tmpl invalid")
	}
	key := r.KeyTmpl
	key = strings.ReplaceAll(key, "{provider}", s.Provider)
	key = strings.ReplaceAll(key, "{merchant_ref}", s.MerchantRef)
	key = strings.ReplaceAll(key, "{payment_ref}", s.PaymentRef)

	conn, err := net.DialTimeout("tcp", r.Addr, 3*time.Second)
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "redis_observe"}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	br := bufio.NewReader(conn)

	if r.Password != "" {
		if err := redisCmd(conn, br, "AUTH", r.Password); err != nil {
			return evidence.Snapshot{ScopeOK: false, Source: "redis_observe"}, err
		}
	}
	if r.DB != 0 {
		if err := redisCmd(conn, br, "SELECT", strconv.Itoa(r.DB)); err != nil {
			return evidence.Snapshot{ScopeOK: false, Source: "redis_observe"}, err
		}
	}
	raw, err := redisGet(conn, br, key)
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "redis_observe"}, err
	}
	if raw == "" {
		return evidence.Snapshot{ScopeOK: true, Source: "redis_observe", Credits: nil, PaymentStatus: "pending", Complete: true}, nil
	}
	var payload struct {
		PaymentStatus string            `json:"payment_status"`
		Credits       []evidence.Credit `json:"credits"`
		Complete      bool              `json:"processing_complete"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "redis_observe"}, fmt.Errorf("redis value not witness JSON: %w", err)
	}
	snap := evidence.Snapshot{
		PaymentStatus: payload.PaymentStatus,
		Credits:       payload.Credits,
		Complete:      payload.Complete,
		Source:        "redis_observe",
		ScopeOK:       true,
	}
	snap.Recalc()
	return snap, nil
}

func redisCmd(conn net.Conn, br *bufio.Reader, parts ...string) error {
	var b strings.Builder
	b.WriteString("*")
	b.WriteString(strconv.Itoa(len(parts)))
	b.WriteString("\r\n")
	for _, p := range parts {
		b.WriteString("$")
		b.WriteString(strconv.Itoa(len(p)))
		b.WriteString("\r\n")
		b.WriteString(p)
		b.WriteString("\r\n")
	}
	if _, err := conn.Write([]byte(b.String())); err != nil {
		return err
	}
	line, err := br.ReadString('\n')
	if err != nil {
		return err
	}
	if strings.HasPrefix(line, "-") {
		return fmt.Errorf("redis: %s", strings.TrimSpace(line))
	}
	return nil
}

func redisGet(conn net.Conn, br *bufio.Reader, key string) (string, error) {
	var b strings.Builder
	b.WriteString("*2\r\n$3\r\nGET\r\n$")
	b.WriteString(strconv.Itoa(len(key)))
	b.WriteString("\r\n")
	b.WriteString(key)
	b.WriteString("\r\n")
	if _, err := conn.Write([]byte(b.String())); err != nil {
		return "", err
	}
	line, err := br.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimSpace(line)
	if line == "$-1" {
		return "", nil
	}
	if !strings.HasPrefix(line, "$") {
		if strings.HasPrefix(line, "-") {
			return "", fmt.Errorf("redis: %s", line)
		}
		return "", fmt.Errorf("unexpected redis reply %q", line)
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil {
		return "", err
	}
	buf := make([]byte, n+2) // data + CRLF
	if _, err := br.Read(buf); err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}

var _ Adapter = (*RedisObserve)(nil)
