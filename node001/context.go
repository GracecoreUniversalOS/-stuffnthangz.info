package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type EndpointDescriptor struct {
	Path        string `json:"path"`
	Method      string `json:"method"`
	ContentType string `json:"content_type"`
	Description string `json:"description"`
}

type SwarmWorkerContract struct {
	WorkerID string   `json:"worker_id"`
	Scope    string   `json:"scope"`
	Paths    []string `json:"allowed_paths"`
	Verify   string   `json:"verify_cmd"`
}

type NodeContextGraph struct {
	SchemaVersion      string                `json:"schema_version"`
	GeneratedUTC       string                `json:"generated_utc"`
	Node               string                `json:"node"`
	Arch               string                `json:"arch"`
	PublicOriginURL    string                `json:"public_origin_url"`
	AntigravityMode    string                `json:"antigravity_mode"`
	AntigravitySession string                `json:"antigravity_session_url"`
	Endpoints          []EndpointDescriptor  `json:"endpoints"`
	Transport          map[string]any        `json:"transport"`
	NodeManifest       map[string]string     `json:"node_manifest_sha256"`
	SwarmContracts     []SwarmWorkerContract `json:"recommended_swarm_contracts"`
}

func parseManifestMap(path string) map[string]string {
	out := make(map[string]string)
	data, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			out[filepath.Base(fields[1])] = fields[0]
		}
	}
	return out
}

func handleContext(w http.ResponseWriter, r *http.Request) {
	exeDir := filepath.Dir(os.Args[0])
	ctx := NodeContextGraph{
		SchemaVersion:      "1.0",
		GeneratedUTC:       time.Now().UTC().Format(time.RFC3339),
		Node:               "NODE_001 // STUFFNTHANGZ.GO",
		Arch:               runtime.GOOS + "/" + runtime.GOARCH,
		PublicOriginURL:    "https://gracecoreuniversalos.github.io/-stuffnthangz.info/",
		AntigravityMode:    "REMOTE_WEB_SESSION (no local agy binary on aarch64)",
		AntigravitySession: "https://antigravity.google.com/remote/f5546adf-0880-4d33-b310-7ff027583707?project=795d47c2-b609-4468-87ae-a038d2f0f1fb",
		Endpoints: []EndpointDescriptor{
			{Path: "/", Method: "GET", ContentType: "text/html", Description: "Zero-dependency Node 001 homepage & 1827 Hz oscilloscope cockpit"},
			{Path: "/metrics", Method: "GET", ContentType: "text/plain; version=0.0.4", Description: "Live Prometheus / OpenMetrics v1 exporter for Node 001 telemetry and GCTL counters"},
			{Path: "/api/context", Method: "GET", ContentType: "application/json", Description: "Machine-readable capability graph, manifest hashes, and /swarm contracts"},
			{Path: "/api/handoff", Method: "GET", ContentType: "text/plain", Description: "Copy-ready cross-model Markdown handoff packet (telemetry + manifests + logs)"},
			{Path: "/api/telemetry", Method: "GET", ContentType: "application/json", Description: "Live chain tip, PCR0, proof debt, OAuth2 status, and uptime metrics"},
			{Path: "/api/telemetry/grafana", Method: "GET", ContentType: "application/json", Description: "Grafana Cloud OTLP / Prometheus telemetry bridge status"},
			{Path: "/api/aws/health", Method: "GET/POST", ContentType: "application/json", Description: "Env-redacted AWS spoke account health dashboard and Bedrock model count ingress"},
			{Path: "/api/aws/agent-toolkit", Method: "GET", ContentType: "application/json", Description: "AWS Agent Toolkit (Bedrock/S3/CloudWatch) integration status"},
			{Path: "/api/amazon", Method: "GET", ContentType: "application/json", Description: "Amazon profile anchor and verified review matrix"},
			{Path: "/api/swarm/forensics", Method: "GET/POST", ContentType: "application/json", Description: "Deterministic multi-node agent swarm registry and hash-chained 4N6 forensic WAL ingress"},
			{Path: "/api/enterprise/roles", Method: "GET/POST", ContentType: "application/json", Description: "Fail-closed RBAC role directory and assignable principal roles"},
			{Path: "/api/enterprise/catalogue", Method: "GET/POST", ContentType: "application/json", Description: "Filterable Co-Created Asset Catalogue across GitHub, aegis-nexus-dbbaa Dev Cloud, Drive, and Edge nodes"},
			{Path: "/api/enterprise/billing", Method: "GET/POST", ContentType: "application/json", Description: "Arbitrary-precision big.Int WAD hash-chained enterprise billing ledger"},
			{Path: "/api/command/virtual", Method: "POST", ContentType: "application/json", Description: "Virtual command queue ingress endpoint"},
			{Path: "/api/spec", Method: "GET", ContentType: "application/json", Description: "Canonical CIRP-v2.1.2-AUTO-V2.2 protocol & 55-byte GCTL wire specification"},
			{Path: "/api/logs", Method: "GET", ContentType: "text/plain", Description: "Tail of recent ~/node001/hub.log runtime output"},
			{Path: "/api/gctl/verify", Method: "POST", ContentType: "application/json", Description: "HTTP GCTL 55-byte frame verifier"},
			{Path: "/api/auth/gemini/login", Method: "GET", ContentType: "text/html", Description: "OAuth2 Authorization Code + PKCE S256 login redirect"},
			{Path: "/api/auth/gemini/callback", Method: "GET", ContentType: "application/json", Description: "Single-use state + PKCE token exchange callback"},
			{Path: "/eject.tar.gz", Method: "GET", ContentType: "application/gzip", Description: "Self-replicating tarball of raw Go source + SHA256SUMS.manifest"},
			{Path: "/healthz", Method: "GET", ContentType: "text/plain", Description: "Liveness probe with PCR0 digest prefix"},
		},
		Transport: map[string]any{
			"http_bind":    "127.0.0.1:8080",
			"udp_ingress":  "127.0.0.1:9137",
			"frame_bytes":  55,
			"epoch_delta":  725846400,
			"wallzero_hex": "0x4F",
		},
		NodeManifest: parseManifestMap(filepath.Join(exeDir, "SHA256SUMS.manifest")),
		SwarmContracts: []SwarmWorkerContract{
			{
				WorkerID: "worker-1-gctl-wire",
				Scope:    "Standalone 55-byte GCTL parser, WallZero guards, and 0 B/op benchmarks",
				Paths:    []string{"gctl.go", "gctl_test.go", "go.mod"},
				Verify:   "go test -v -race -bench=. -benchmem ./...",
			},
			{
				WorkerID: "worker-2-oauth-pkce",
				Scope:    "Fail-closed OAuth2 PKCE S256 state machine and httptest suite",
				Paths:    []string{"auth.go", "auth_test.go"},
				Verify:   "go test -v -race -run TestGeminiOAuth ./...",
			},
			{
				WorkerID: "worker-3-isabelle-proof",
				Scope:    "Formal Isabelle2026 Layer 0 & Epistemic Firewall proofs (sorry=0)",
				Paths:    []string{"/tmp/gracecore_epistemic/isabelle/GraceCore_Epistemic_Firewall.thy"},
				Verify:   "isabelle build -v -D /tmp/gracecore_epistemic/isabelle",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(ctx)
}
