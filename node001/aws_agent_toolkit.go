package main

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
)

type AWSAgentToolkitSpec struct {
	ProfileName    string   `json:"profile_name"`
	OrgID          string   `json:"org_id"`
	AccountID      string   `json:"account_id"`
	CoadminHandle  string   `json:"coadmin_handle"`
	Region         string   `json:"region"`
	AgentName      string   `json:"agent_name"`
	IAMRoleARN     string   `json:"iam_role_arn"`
	SupportedTools []string `json:"supported_tools"`
	EndpointRoute  string   `json:"endpoint_route"`
	AWSCLIReady    bool     `json:"aws_cli_ready"`
	Status         string   `json:"status"`
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func handleAWSAgentToolkit(w http.ResponseWriter, r *http.Request) {
	_, err := exec.LookPath("aws")
	cliReady := err == nil
	profile := getEnvOrDefault("AWS_PROFILE", "gracecore")
	status := "CONFIGURED_PENDING_CLI_LOGIN"
	if cliReady && os.Getenv("AWS_PROFILE") != "" {
		status = "AWS_CLI_PROFILE_BOUND"
	}

	spec := AWSAgentToolkitSpec{
		ProfileName:   profile,
		OrgID:         getEnvOrDefault("AWS_ORG_ID", "REDACTED_PUBLIC_SUBSTRATE"),
		AccountID:     getEnvOrDefault("AWS_ACCOUNT_ID", "REDACTED_PUBLIC_SUBSTRATE"),
		CoadminHandle: "coadmin_antigravity@stuffnthangz.go",
		Region:        getEnvOrDefault("AWS_DEFAULT_REGION", "us-east-1"),
		AgentName:     "GraceCore-AWS-Agent-Toolkit",
		IAMRoleARN:    getEnvOrDefault("AWS_IAM_ROLE_ARN", "arn:aws:iam::REDACTED:role/GraceCoreAgentRole"),
		SupportedTools: []string{
			"bedrock:InvokeAgent",
			"s3:PutObject",
			"s3:GetObject",
			"cloudwatch:PutMetricData",
		},
		EndpointRoute: "/api/aws/agent-toolkit",
		AWSCLIReady:   cliReady,
		Status:        status,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(spec)
}
