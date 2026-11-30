package validate

import (
	"fmt"
	"regexp"
	"strings"
)

// SQLSelectOnly hardens witness queries — blocks UNION/multi-statement/mutations/comments abuse.

var (
	reSQLComment   = regexp.MustCompile(`(?i)/\*|\*/|--`)
	reSQLDangerous = regexp.MustCompile(`(?i)\b(INSERT|UPDATE|DELETE|DROP|ALTER|TRUNCATE|MERGE|GRANT|REVOKE|COPY|LOAD\s+DATA|INTO\s+OUTFILE|INTO\s+DUMPFILE|EXECUTE|XP_)\b`)
	reSQLUnion     = regexp.MustCompile(`(?i)\bUNION\b`)
	reSQLSemi      = regexp.MustCompile(`;`)
)

func SQLSelectOnly(query string) error {
	q := strings.TrimSpace(query)
	if q == "" {
		return fmt.Errorf("validate: empty SQL")
	}
	if len(q) > 8_000 {
		return fmt.Errorf("validate: SQL too long")
	}
	if reSQLComment.MatchString(q) {
		return fmt.Errorf("validate: SQL comments forbidden")
	}
	if reSQLSemi.MatchString(q) {
		return fmt.Errorf("validate: multiple SQL statements forbidden")
	}
	upper := strings.ToUpper(q)
	if !strings.HasPrefix(upper, "SELECT") && !strings.HasPrefix(upper, "WITH") {
		return fmt.Errorf("validate: only SELECT/WITH (read-only CTE) allowed")
	}
	if reSQLUnion.MatchString(q) {
		return fmt.Errorf("validate: UNION forbidden in witness queries")
	}
	if reSQLDangerous.MatchString(q) {
		return fmt.Errorf("validate: mutating or dangerous SQL keyword forbidden")
	}
	// Require positional bind markers for subject scope (defense in depth).
	if strings.Count(q, "?") < 3 {
		return fmt.Errorf("validate: SQL must use at least 3 '?' binds (provider, merchant_ref, payment_ref)")
	}
	return nil
}
