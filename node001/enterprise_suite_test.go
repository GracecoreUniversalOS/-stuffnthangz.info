package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleEnterpriseBillingBigIntWAD(t *testing.T) {
	enterpriseLedger.mu.Lock()
	enterpriseLedger.txCount = 0
	enterpriseLedger.totalWAD.SetInt64(0)
	enterpriseLedger.chainHead = Seq039Head
	enterpriseLedger.entries = enterpriseLedger.entries[:0]
	enterpriseLedger.mu.Unlock()

	// 1. GET must be read-only
	getRec := httptest.NewRecorder()
	handleEnterpriseBilling(getRec, httptest.NewRequest(http.MethodGet, "/api/enterprise/billing", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET expected 200, got %d", getRec.Code)
	}
	var snap EnterpriseSuiteResponse
	if err := json.Unmarshal(getRec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if snap.TxCount != 0 || snap.TotalSettledWAD != "0" {
		t.Fatalf("GET mutated state: tx=%d wad=%s", snap.TxCount, snap.TotalSettledWAD)
	}

	// 2. POST 10^24 WAD ($1,000,000.00 in 1e18 WAD — exceeds uint64, exact in big.Int)
	payload := `{"account_handle":"ansun@stuffnthangz.info","amount_wad":"1000000000000000000000000","currency":"USD_WAD"}`
	postRec := httptest.NewRecorder()
	handleEnterpriseBilling(postRec, httptest.NewRequest(http.MethodPost, "/api/enterprise/billing", bytes.NewBufferString(payload)))
	if postRec.Code != http.StatusCreated {
		t.Fatalf("POST expected 201, got %d: %s", postRec.Code, postRec.Body.String())
	}
	if err := json.Unmarshal(postRec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("invalid post json: %v", err)
	}
	if snap.TxCount != 1 || snap.TotalSettledWAD != "1000000000000000000000000" {
		t.Fatalf("unexpected big.Int settlement: %+v", snap)
	}
	if len(snap.RecentLedger) != 1 || snap.RecentLedger[0].PrevEntrySHA256 != Seq039Head {
		t.Fatalf("unexpected hash chain: %+v", snap.RecentLedger)
	}

	// 3. Reject negative/invalid WAD (422) and unsupported methods (405)
	badRec := httptest.NewRecorder()
	handleEnterpriseBilling(badRec, httptest.NewRequest(http.MethodPost, "/api/enterprise/billing", bytes.NewBufferString(`{"amount_wad":"-5"}`)))
	if badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for negative WAD, got %d", badRec.Code)
	}

	methodRec := httptest.NewRecorder()
	handleEnterpriseBilling(methodRec, httptest.NewRequest(http.MethodDelete, "/api/enterprise/billing", nil))
	if methodRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for DELETE, got %d", methodRec.Code)
	}
}
