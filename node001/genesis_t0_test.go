package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"testing"
)

// LedgerStateExt mirrors GraceCore_Finance_Invariants.thy Sections 2, 3, and 5.
type LedgerStateExt struct {
	Balances            map[string]int64
	PromotionAllowed    bool
	ProofDebtSorry      uint64
	RealizedCashRevenue int64
	RealizedCashSpend   int64
	ReplacementValue    int64
	WallZeroTrapActive  bool
}

// T0GenesisState returns the concrete t0 genesis state proven in Section 5.
func T0GenesisState() LedgerStateExt {
	return LedgerStateExt{
		Balances:            map[string]int64{},
		PromotionAllowed:    false,
		ProofDebtSorry:      0,
		RealizedCashRevenue: 0,
		RealizedCashSpend:   0,
		ReplacementValue:    0,
		WallZeroTrapActive:  true,
	}
}

func (s LedgerStateExt) IsStrictZeroBasis() bool {
	return s.RealizedCashRevenue == 0 && s.RealizedCashSpend == 0 && s.ReplacementValue == 0
}

func (s LedgerStateExt) IsFailClosed() bool {
	return s.WallZeroTrapActive && !s.PromotionAllowed && s.ProofDebtSorry == 0
}

// EncodeJCS implements the RFC 8785 canonical byte serializer from Section 4A.
func (s LedgerStateExt) EncodeJCS() []byte {
	var buf bytes.Buffer
	buf.WriteString(`{"balances":{`)

	keys := make([]string, 0, len(s.Balances))
	for k := range s.Balances {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		keyJSON, _ := json.Marshal(k)
		fmt.Fprintf(&buf, `%s:%d`, keyJSON, s.Balances[k])
	}

	fmt.Fprintf(&buf,
		`},"promotion_allowed":%t,"proof_debt_sorry":%d,"realized_cash_revenue":%d,"realized_cash_spend":%d,"replacement_value":%d,"wall_zero_trap_active":%t}`,
		s.PromotionAllowed,
		s.ProofDebtSorry,
		s.RealizedCashRevenue,
		s.RealizedCashSpend,
		s.ReplacementValue,
		s.WallZeroTrapActive,
	)
	return buf.Bytes()
}

func (s LedgerStateExt) StateRootSHA256() [32]byte {
	return sha256.Sum256(s.EncodeJCS())
}

func TestT0GenesisStateRootInvariant(t *testing.T) {
	t0 := T0GenesisState()

	if !t0.IsStrictZeroBasis() {
		t.Fatalf("t0 failed is_strict_zero_basis")
	}
	if !t0.IsFailClosed() {
		t.Fatalf("t0 failed is_fail_closed")
	}

	const expectedJCS = `{"balances":{},"promotion_allowed":false,"proof_debt_sorry":0,"realized_cash_revenue":0,"realized_cash_spend":0,"replacement_value":0,"wall_zero_trap_active":true}`
	gotJCS := string(t0.EncodeJCS())
	if gotJCS != expectedJCS {
		t.Fatalf("JCS canonical mismatch:\ngot:  %s\nwant: %s", gotJCS, expectedJCS)
	}

	t0Hash := t0.StateRootSHA256()
	t.Logf("[✓] t0 Genesis JCS SHA-256 Root: %s", hex.EncodeToString(t0Hash[:]))

	mutations := []struct {
		name   string
		mutate func(*LedgerStateExt)
	}{
		{"UnauthorizedPromotion", func(s *LedgerStateExt) { s.PromotionAllowed = true }},
		{"WallZeroTrapDisabled", func(s *LedgerStateExt) { s.WallZeroTrapActive = false }},
		{"NonZeroCashSpend", func(s *LedgerStateExt) { s.RealizedCashSpend = 1 }},
		{"NonZeroCashRevenue", func(s *LedgerStateExt) { s.RealizedCashRevenue = 1 }},
		{"ProofDebtIntroduced", func(s *LedgerStateExt) { s.ProofDebtSorry = 1 }},
	}

	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			sPrime := T0GenesisState()
			tc.mutate(&sPrime)
			if sPrime.StateRootSHA256() == t0Hash {
				t.Fatalf("mutation %s collided with t0 genesis root", tc.name)
			}
			if sPrime.IsStrictZeroBasis() && sPrime.IsFailClosed() {
				t.Fatalf("mutation %s still satisfied zero-basis & fail-closed predicates", tc.name)
			}
		})
	}
}
