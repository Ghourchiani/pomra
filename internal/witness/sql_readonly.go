package witness

import (
	"database/sql"
	"fmt"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// SQLReadonly is an OPTIONAL Witness adapter (SELECT-only).
type SQLReadonly struct {
	DB    *sql.DB
	Query string
}

func (s *SQLReadonly) Caps() evidence.Capabilities {
	return evidence.Capabilities{
		CreditsByRef: true, CreditAmounts: true, PaymentStatus: true,
		Completion: true, ReadOnly: true,
	}
}

func (s *SQLReadonly) ValidateQuery() error {
	return validate.SQLSelectOnly(s.Query)
}

func (s *SQLReadonly) Snapshot(sub evidence.Subject) (evidence.Snapshot, error) {
	if err := s.ValidateQuery(); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "sql"}, err
	}
	if s.DB == nil {
		return evidence.Snapshot{ScopeOK: false, Source: "sql"}, fmt.Errorf("db not configured (optional adapter disabled)")
	}
	rows, err := s.DB.Query(s.Query, sub.Provider, sub.MerchantRef, sub.PaymentRef)
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "sql"}, err
	}
	defer rows.Close()
	snap := evidence.Snapshot{Source: "sql", ScopeOK: true}
	n := 0
	for rows.Next() {
		n++
		if n > validate.MaxCreditsExpect {
			return evidence.Snapshot{ScopeOK: false, Source: "sql"}, fmt.Errorf("too many credit rows")
		}
		var c evidence.Credit
		var status string
		var complete bool
		if err := rows.Scan(&c.CreditID, &c.Amount, &c.Currency, &status, &complete); err != nil {
			return evidence.Snapshot{ScopeOK: false, Source: "sql"}, err
		}
		if err := validate.Ref("credit_id", c.CreditID); err != nil {
			return evidence.Snapshot{ScopeOK: false, Source: "sql"}, err
		}
		if err := validate.Amount("credit.amount", c.Amount); err != nil {
			return evidence.Snapshot{ScopeOK: false, Source: "sql"}, err
		}
		if err := validate.Currency(c.Currency); err != nil {
			return evidence.Snapshot{ScopeOK: false, Source: "sql"}, err
		}
		snap.Credits = append(snap.Credits, c)
		snap.PaymentStatus = status
		snap.Complete = complete
	}
	snap.Recalc()
	return snap, rows.Err()
}
