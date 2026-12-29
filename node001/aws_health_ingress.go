package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

type AWSHealthReport struct {
	AccountID       string   `json:"account_id"`
	AccountName     string   `json:"account_name"`
	Region          string   `json:"region"`
	BedrockModels   int      `json:"bedrock_models_listed"`
	OpenIssuesCount int      `json:"open_issues_count"`
	ActionItems     []string `json:"action_items"`
	MarkdownBody    string   `json:"markdown_body"`
	UpdatedAt       string   `json:"updated_at"`
	Status          string   `json:"status"`
}

type awsHealthStore struct {
	mu     sync.RWMutex
	report AWSHealthReport
}

func defaultSpokeAccountID() string {
	if v := os.Getenv("AWS_SPOKE_ACCOUNT_ID"); v != "" {
		return v
	}
	return "REDACTED_PUBLIC_SUBSTRATE"
}

var healthStore = &awsHealthStore{
	report: AWSHealthReport{
		AccountID:       defaultSpokeAccountID(),
		AccountName:     "Gracecore UOS",
		Region:          "us-east-1",
		BedrockModels:   103,
		OpenIssuesCount: 0,
		ActionItems: []string{
			"High: Create spend guardrails / AWS Budgets with SNS alerts",
			"Medium: Confirm health:DescribeEvents IAM permissions",
			"Medium: Audit IAM root MFA and user access keys",
		},
		MarkdownBody: "# AWS Handoff Report: Gracecore UOS\n\n" +
			"- Region: us-east-1\n" +
			"- Open & Recent Issues: 0\n" +
			"- Scheduled Changes: 0\n" +
			"- Bedrock Text Models Listed: 103\n",
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		Status:    "HEALTH_TELEMETRY_INGESTED_ZERO_ISSUES",
	},
}

func (s *awsHealthStore) snapshotLocked() AWSHealthReport {
	snap := s.report
	snap.AccountID = defaultSpokeAccountID()
	items := make([]string, len(s.report.ActionItems))
	copy(items, s.report.ActionItems)
	snap.ActionItems = items
	return snap
}

func handleAWSHealthIngress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		healthStore.mu.RLock()
		snap := healthStore.snapshotLocked()
		healthStore.mu.RUnlock()

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(snap)

	case http.MethodPost:
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil {
			http.Error(w, `{"error":"payload too large or unreadable"}`, http.StatusBadRequest)
			return
		}
		healthStore.mu.Lock()
		healthStore.report.MarkdownBody = string(body)
		healthStore.report.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		healthStore.report.Status = "HEALTH_TELEMETRY_UPDATED_VIA_POST"
		snap := healthStore.snapshotLocked()
		healthStore.mu.Unlock()

		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(snap)

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}
