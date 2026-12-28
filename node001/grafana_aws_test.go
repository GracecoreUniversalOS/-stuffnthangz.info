package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleGrafanaTelemetry(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/telemetry/grafana", nil)
	handleGrafanaTelemetry(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var spec GrafanaTelemetrySpec
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if spec.EndpointRoute != "/api/telemetry/grafana" || spec.IngressStatus != "GRAFANA_CLOUD_BOUND" {
		t.Fatalf("unexpected grafana spec: %+v", spec)
	}
}

func TestHandleAWSAgentToolkitRedaction(t *testing.T) {
	t.Setenv("AWS_ORG_ID", "")
	t.Setenv("AWS_ACCOUNT_ID", "")
	t.Setenv("AWS_IAM_ROLE_ARN", "")
	t.Setenv("AWS_PROFILE", "")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/aws/agent-toolkit", nil)
	handleAWSAgentToolkit(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var spec AWSAgentToolkitSpec
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if spec.OrgID != "REDACTED_PUBLIC_SUBSTRATE" || spec.AccountID != "REDACTED_PUBLIC_SUBSTRATE" {
		t.Fatalf("expected redacted defaults, got org=%q account=%q", spec.OrgID, spec.AccountID)
	}
	if spec.EndpointRoute != "/api/aws/agent-toolkit" {
		t.Fatalf("unexpected endpoint route: %q", spec.EndpointRoute)
	}
}
