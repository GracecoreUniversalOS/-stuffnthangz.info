package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestHandleAWSHealthIngress(t *testing.T) {
	t.Setenv("AWS_SPOKE_ACCOUNT_ID", "")

	getRec := httptest.NewRecorder()
	handleAWSHealthIngress(getRec, httptest.NewRequest(http.MethodGet, "/api/aws/health", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET expected 200, got %d", getRec.Code)
	}
	var rpt AWSHealthReport
	if err := json.Unmarshal(getRec.Body.Bytes(), &rpt); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if rpt.AccountID != "REDACTED_PUBLIC_SUBSTRATE" || rpt.BedrockModels != 103 {
		t.Fatalf("unexpected report: %+v", rpt)
	}

	// Verify concurrent GET + POST passes race detector cleanly
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			handleAWSHealthIngress(rec, httptest.NewRequest(http.MethodPost, "/api/aws/health", bytes.NewBufferString("# Updated")))
			if rec.Code != http.StatusAccepted {
				t.Errorf("POST expected 202, got %d", rec.Code)
			}
		}()
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			handleAWSHealthIngress(rec, httptest.NewRequest(http.MethodGet, "/api/aws/health", nil))
			if rec.Code != http.StatusOK {
				t.Errorf("concurrent GET expected 200, got %d", rec.Code)
			}
		}()
	}
	wg.Wait()

	delRec := httptest.NewRecorder()
	handleAWSHealthIngress(delRec, httptest.NewRequest(http.MethodDelete, "/api/aws/health", nil))
	if delRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE expected 405, got %d", delRec.Code)
	}
}
