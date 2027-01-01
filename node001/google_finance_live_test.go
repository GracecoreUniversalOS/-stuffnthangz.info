package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleGoogleFinanceLive_GET(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/finance/live", nil)
	handleGoogleFinanceLive(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp FinanceLiveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if len(resp.Tickers) < 2 {
		t.Fatalf("expected at least 2 market tickers, got %d", len(resp.Tickers))
	}

	for i := 1; i < len(resp.Tickers); i++ {
		if resp.Tickers[i-1].Symbol >= resp.Tickers[i].Symbol {
			t.Fatalf("tickers not sorted deterministically at index %d", i)
		}
	}
}

func TestHandleGoogleFinanceLive_MethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/finance/live", nil)
	handleGoogleFinanceLive(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}
