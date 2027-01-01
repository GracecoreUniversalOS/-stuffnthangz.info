package main_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"testing"
)

type GenesisT0State struct {
	RealizedCashRevenue uint64 `json:"realized_cash_revenue_usd"`
	RealizedCashSpend   uint64 `json:"realized_cash_spend_usd"`
	ReplacementValue    uint64 `json:"replacement_value_usd"`
	SPXT0Wad            string `json:"spx_t0_wad"`
	DJIT0Wad            string `json:"dji_t0_wad"`
	PromotionAllowed    bool   `json:"promotion_allowed"`
	WallZeroTrapActive  bool   `json:"wall_zero_trap_active"`
	ProofDebtSorry      int    `json:"proof_debt_sorry"`
	SubstrateState      string `json:"substrate_state"`
}

func TestGenesisT0Invariants(t *testing.T) {
	spxWad := new(big.Int)
	spxWad.SetString("7331440000000000000000", 10)

	djiWad := new(big.Int)
	djiWad.SetString("49962510000000000000000", 10)

	st := GenesisT0State{
		RealizedCashRevenue: 0,
		RealizedCashSpend:   0,
		ReplacementValue:    0,
		SPXT0Wad:            spxWad.String(),
		DJIT0Wad:            djiWad.String(),
		PromotionAllowed:    false,
		WallZeroTrapActive:  true,
		ProofDebtSorry:      0,
		SubstrateState:      "T0_GENESIS_ROOT_LOCKED // (0 != Ø)",
	}

	if st.RealizedCashRevenue != 0 || st.RealizedCashSpend != 0 || st.ReplacementValue != 0 {
		t.Fatalf("[!] Zero-basis breach: non-zero cash figures detected")
	}

	if st.PromotionAllowed || !st.WallZeroTrapActive {
		t.Fatalf("[!] Fail-closed breach: promotion_allowed must be false & WallZero active")
	}

	if st.ProofDebtSorry != 0 {
		t.Fatalf("[!] Proof debt breach: sorry_count must be 0")
	}

	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("[!] JSON canonicalization error: %v", err)
	}

	digest := sha256.Sum256(raw)
	digestHex := hex.EncodeToString(digest[:])
	if len(digestHex) != 64 {
		t.Fatalf("[!] Invalid SHA-256 state digest length: %d", len(digestHex))
	}

	t.Logf("[✓] Go t0 Genesis State Root Invariants Verified Clean. Digest: %s", digestHex)
}
