package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleCoAdminQuorum_GET(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/coadmin/quorum", nil)
	rec := httptest.NewRecorder()
	handleCoAdminQuorum(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	var resp CoAdminQuorumResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode quorum response: %v", err)
	}
	if resp.Status != "DUAL_PHYSICAL_QUORUM_VERIFIED_READONLY" {
		t.Fatalf("unexpected status: %s", resp.Status)
	}
	if resp.Quorum.CoAdmin1.Authority != "SHIVA_0x186" {
		t.Fatalf("expected SHIVA_0x186 anchor, got %s", resp.Quorum.CoAdmin1.Authority)
	}
	if resp.Quorum.CoAdmin2.Email != "jasonallenperry@gmail.com" {
		t.Fatalf("expected jasonallenperry@gmail.com, got %s", resp.Quorum.CoAdmin2.Email)
	}
	if resp.Quorum.PromotionAllowed {
		t.Fatalf("promotion_allowed must remain false")
	}
	const expectedCommit = "2fc1e912beadbf879f050fa8859fe168e10b37713beb7961914f657d1b50aaa6"
	if resp.QuorumCommitmentSHA256 != expectedCommit {
		t.Fatalf("Go/Python JCS commitment mismatch: want %s, got %s", expectedCommit, resp.QuorumCommitmentSHA256)
	}
	if resp.CanonicalBytesLen != 908 {
		t.Fatalf("expected 908 canonical bytes, got %d", resp.CanonicalBytesLen)
	}
	if !resp.ReadOnly {
		t.Fatalf("quorum endpoint must declare read_only=true")
	}
}

func TestHandleCoAdminQuorum_MethodNotAllowed(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		req := httptest.NewRequest(method, "/api/coadmin/quorum", nil)
		rec := httptest.NewRecorder()
		handleCoAdminQuorum(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s expected 405 Method Not Allowed, got %d", method, rec.Code)
		}
	}
}

func TestCoAdminQuorumRejectsSelfEscalationAndDebt(t *testing.T) {
	p := CanonicalCoAdminQuorumPayload()
	p.PromotionAllowed = true
	if _, _, ok := VerifyCoAdminQuorumPayload(p); ok {
		t.Fatal("expected promotion_allowed=true to fail closed")
	}

	p = CanonicalCoAdminQuorumPayload()
	p.CoAdmin2.Email = p.CoAdmin1.Email
	if _, _, ok := VerifyCoAdminQuorumPayload(p); ok {
		t.Fatal("expected duplicate co-admin email to fail closed")
	}

	p = CanonicalCoAdminQuorumPayload()
	p.ProofDebt.Sorry = 1
	if _, _, ok := VerifyCoAdminQuorumPayload(p); ok {
		t.Fatal("expected non-zero proof debt to fail closed")
	}
}
