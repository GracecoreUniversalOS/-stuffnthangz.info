package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlePrometheusMetrics(t *testing.T) {
	req, err := http.NewRequest("GET", "/metrics", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handlePrometheusMetrics)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	contentType := rr.Header().Get("Content-Type")
	if !strings.Contains(contentType, "text/plain") {
		t.Errorf("handler returned wrong content-type: got %v", contentType)
	}

	body := rr.Body.String()
	expectedGauges := []string{
		"node001_cpu_core7_frequency_hz",
		"node001_gctl_udp9137_allocs_bytes",
		"node001_lyapunov_energy_wad",
		"node001_isabelle_proof_debt_count",
	}

	for _, gauge := range expectedGauges {
		if !strings.Contains(body, gauge) {
			t.Errorf("metrics payload missing gauge %s", gauge)
		}
	}
}
