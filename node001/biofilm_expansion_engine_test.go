package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleBiofilmExpansionIngress(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/biofilm/expansion", nil)
	handleBiofilmExpansionIngress(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp BiofilmResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if len(resp.Tentacles) < 3 {
		t.Fatalf("expected at least 3 active biofilm tentacles, got %d", len(resp.Tentacles))
	}

	// Verify JCS deterministic sorting
	for i := 1; i < len(resp.Tentacles); i++ {
		if resp.Tentacles[i-1].TentacleID >= resp.Tentacles[i].TentacleID {
			t.Fatalf("tentacles not sorted deterministically at index %d", i)
		}
	}
}
