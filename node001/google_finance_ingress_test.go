package main

import (
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleFinanceAnomalyIngress(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/finance/ingress", nil)
	handleFinanceAnomalyIngress(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp FinanceAnomalyResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if resp.SPXWad != "7331440000000000000000" {
		t.Fatalf("unexpected spx_wad: %s", resp.SPXWad)
	}
	if resp.DJIWad != "49962510000000000000000" {
		t.Fatalf("unexpected dji_wad: %s", resp.DJIWad)
	}

	dji, ok := new(big.Int).SetString(resp.DJIWad, 10)
	if !ok || dji.Sign() <= 0 {
		t.Fatalf("dji_wad failed big.Int parse: %s", resp.DJIWad)
	}
	if resp.EpochDelta != 725846400 {
		t.Fatalf("expected epoch_delta_s 725846400, got %d", resp.EpochDelta)
	}
	if resp.ProofDebtSorry != 0 {
		t.Fatalf("expected proof_debt_sorry 0, got %d", resp.ProofDebtSorry)
	}
}

func TestHandleFinanceAnomalyIngress_MethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/finance/ingress", nil)
	handleFinanceAnomalyIngress(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}
