package witness_test

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

// Tiny RESP server so redis_observe has a real e2e without Redis deps.
func TestRedisObserveE2E(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	val := `{"payment_status":"credited","credits":[{"credit_id":"r1","amount":10000,"currency":"IRR"}],"processing_complete":true}`
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		// read GET command (skip AUTH/SELECT if any) — consume until we see GET
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if strings.HasPrefix(line, "*") {
				// array — read remaining lines for one command
				var parts []string
				n := 0
				fmt.Sscanf(line, "*%d", &n)
				for i := 0; i < n; i++ {
					lenLine, _ := br.ReadString('\n')
					var L int
					fmt.Sscanf(lenLine, "$%d", &L)
					buf := make([]byte, L+2)
					_, _ = br.Read(buf)
					parts = append(parts, string(buf[:L]))
				}
				if len(parts) >= 1 && strings.EqualFold(parts[0], "GET") {
					bulk := fmt.Sprintf("$%d\r\n%s\r\n", len(val), val)
					_, _ = conn.Write([]byte(bulk))
					return
				}
				_, _ = conn.Write([]byte("+OK\r\n"))
			}
		}
	}()

	r := &witness.RedisObserve{Addr: ln.Addr().String(), KeyTmpl: "pomra:{payment_ref}"}
	snap, err := r.Snapshot(evidence.Subject{PaymentRef: "p9"})
	if err != nil || !snap.ScopeOK || snap.CreditCount != 1 || snap.Source != "redis_observe" {
		t.Fatalf("redis e2e: %+v err=%v", snap, err)
	}
}
