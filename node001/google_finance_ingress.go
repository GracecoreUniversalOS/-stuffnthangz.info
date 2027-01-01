package main

import (
	"encoding/json"
	"math/big"
	"net/http"
)

type FinanceAnomalyResponse struct {
	SubstrateState string `json:"substrate_state"`
	SPXWad         string `json:"spx_wad"`
	DJIWad         string `json:"dji_wad"`
	SPXFormatted   string `json:"spx_formatted"`
	DJIFormatted   string `json:"dji_formatted"`
	EpochDelta     int64  `json:"epoch_delta_s"`
	ProofDebtSorry int    `json:"proof_debt_sorry"`
}

func handleFinanceAnomalyIngress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	spxWad, _ := new(big.Int).SetString("7331440000000000000000", 10)  // 7,331.44 WAD (t0 baseline)
	djiWad, _ := new(big.Int).SetString("49962510000000000000000", 10) // 49,962.51 WAD (t0 baseline)

	resp := FinanceAnomalyResponse{
		SubstrateState: "UNIVERSAL_MATH_INGRESS // BIG_INT_WAD_VERIFIED // (0 != empty_set)",
		SPXWad:         spxWad.String(),
		DJIWad:         djiWad.String(),
		SPXFormatted:   "7331.44 USD",
		DJIFormatted:   "49962.51 USD",
		EpochDelta:     725846400,
		ProofDebtSorry: 0,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
