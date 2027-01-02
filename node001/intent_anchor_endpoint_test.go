package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleIntentAnchor_GET(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/intent/anchor", nil)
	w := httptest.NewRecorder()

	handleIntentAnchor(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp IntentAnchorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if resp.Status != "INTENT_ANCHOR_VERIFIED_READONLY" {
		t.Fatalf("unexpected status: %s", resp.Status)
	}
	if len(resp.Attestation) != 64 {
		t.Fatalf("expected 64-hex attestation digest, got len=%d", len(resp.Attestation))
	}
	if resp.Contract == nil || resp.Contract.AllowMutation {
		t.Fatalf("expected non-nil read-only IntentContract with AllowMutation=false")
	}
}

func TestHandleIntentAnchor_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/intent/anchor", nil)
	w := httptest.NewRecorder()

	handleIntentAnchor(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", w.Code)
	}
}
