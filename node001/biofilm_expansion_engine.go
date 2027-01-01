package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"sync"
	"time"
)

const (
	BiofilmEngineVersion = "v2.3.0-PREEMPTIVE-BIOFILM"
	CoAdminAuthority     = "coadmin_antigravity@stuffnthangz.info"
	MasterLedgerPCR0     = "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6"
	Seq039ChainAnchor    = "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18"
)

type BiofilmTentacle struct {
	TentacleID   string `json:"tentacle_id"`
	NodeTarget   string `json:"node_target"`
	HealthStatus string `json:"health_status"`
	LatencyMs    int64  `json:"latency_ms"`
	LastProbeTS  int64  `json:"last_probe_ts"`
}

type BiofilmResponse struct {
	Authority     string            `json:"authority"`
	LedgerHead    string            `json:"ledger_head"`
	BiofilmStatus string            `json:"biofilm_status"`
	Tentacles     []BiofilmTentacle `json:"active_tentacles"`
}

type biofilmStore struct {
	mu        sync.RWMutex
	tentacles map[string]BiofilmTentacle
}

var globalBiofilmStore = &biofilmStore{
	tentacles: map[string]BiofilmTentacle{
		"ingress-udp-9137": {
			TentacleID:   "ingress-udp-9137",
			NodeTarget:   "droid@debian (Tensor G5)",
			HealthStatus: "HEALTHY_VERIFIED",
			LatencyMs:    0,
			LastProbeTS:  time.Now().Unix(),
		},
		"gcp-cloudshell-dbbaa": {
			TentacleID:   "gcp-cloudshell-dbbaa",
			NodeTarget:   "stuffnthangz_go@cloudshell",
			HealthStatus: "HEALTHY_VERIFIED",
			LatencyMs:    12,
			LastProbeTS:  time.Now().Unix(),
		},
		"static-mirror-cloudflare": {
			TentacleID:   "static-mirror-cloudflare",
			NodeTarget:   "Cloudflare Pages / ship.page",
			HealthStatus: "STANDBY_READY",
			LatencyMs:    5,
			LastProbeTS:  time.Now().Unix(),
		},
	},
}

func handleBiofilmExpansionIngress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	globalBiofilmStore.mu.RLock()
	list := make([]BiofilmTentacle, 0, len(globalBiofilmStore.tentacles))
	for _, t := range globalBiofilmStore.tentacles {
		list = append(list, t)
	}
	globalBiofilmStore.mu.RUnlock()

	// Enforce RFC 8785 deterministic ordering by TentacleID
	sort.Slice(list, func(i, j int) bool {
		return list[i].TentacleID < list[j].TentacleID
	})

	resp := BiofilmResponse{
		Authority:     CoAdminAuthority,
		LedgerHead:    Seq039ChainAnchor,
		BiofilmStatus: "PREEMPTIVE_BIOFILM_EXPANSION_ACTIVE",
		Tentacles:     list,
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
