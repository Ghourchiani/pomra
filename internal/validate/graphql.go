package validate

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	reGQLMutation = regexp.MustCompile(`(?i)\bmutation\b`)
	reGQLSub      = regexp.MustCompile(`(?i)\bsubscription\b`)
)

func GraphQLQuery(q string) error {
	q = strings.TrimSpace(q)
	if q == "" {
		return fmt.Errorf("validate: graphql query required")
	}
	if len(q) > 16_000 {
		return fmt.Errorf("validate: graphql query too long")
	}
	if reGQLMutation.MatchString(q) || reGQLSub.MatchString(q) {
		return fmt.Errorf("validate: graphql mutation/subscription forbidden (read-only witness)")
	}
	lower := strings.ToLower(q)
	if !strings.Contains(lower, "query") && !strings.Contains(q, "{") {
		return fmt.Errorf("validate: graphql document must contain a query selection")
	}
	return nil
}
