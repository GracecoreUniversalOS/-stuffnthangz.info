package main

import (
	"encoding/json"
	"net/http"
)

type GrafanaTelemetrySpec struct {
	GrafanaURL       string   `json:"grafana_url"`
	CoadminHandle    string   `json:"coadmin_handle"`
	SubstrateHost    string   `json:"substrate_host"`
	SeqHead          string   `json:"seq_head"`
	PCR0Root         string   `json:"pcr0_root"`
	ActiveMetrics    []string `json:"active_metrics"`
	EndpointRoute    string   `json:"endpoint_route"`
	MetricsFormat    string   `json:"metrics_format"`
	IngressStatus    string   `json:"ingress_status"`
}

func handleGrafanaTelemetry(w http.ResponseWriter, r *http.Request) {
	spec := GrafanaTelemetrySpec{
		GrafanaURL:    "https://vividwren2345.grafana.net/",
		CoadminHandle: "coadmin_antigravity@stuffnthangz.go",
		SubstrateHost: "droid@debian (Tensor G5 aarch64)",
		SeqHead:       "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18",
		PCR0Root:      "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6",
		ActiveMetrics: []string{
			"node001_cpu_core7_frequency_hz",
			"node001_gctl_udp9137_allocs_bytes",
			"node001_lyapunov_energy_wad",
			"node001_isabelle_proof_debt_count",
		},
		EndpointRoute: "/api/telemetry/grafana",
		MetricsFormat: "PROMETHEUS_OPENMETRICS_V1",
		IngressStatus: "GRAFANA_CLOUD_BOUND",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(spec)
}
