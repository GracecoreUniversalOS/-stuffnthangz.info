package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleEnterpriseSuiteProvisioning(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/enterprise/suite", nil)
	handleEnterpriseSuiteProvisioning(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var cfg EnterpriseSuiteConfig
	if err := json.Unmarshal(rec.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if cfg.IdentityRecord.PrimaryEmail != "ansun@stuffnthangz.info" {
		t.Fatalf("unexpected primary email: %s", cfg.IdentityRecord.PrimaryEmail)
	}
}

func TestHandleGemma4SwarmConnections(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/gemma4/connections", nil)
	handleGemma4SwarmConnections(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp Gemma4SwarmResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if resp.TotalConnections < 3 {
		t.Fatalf("expected at least 3 Gemma 4 connections, got %d", resp.TotalConnections)
	}
}
