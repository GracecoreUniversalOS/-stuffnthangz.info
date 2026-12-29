package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	SwarmEngineVersion = "v2.2.0-4N6-FORENSICS-WAL"
	CoAdminIdentity    = "coadmin_antigravity@stuffnthangz.info"
	CloudShellProject  = "aegis-nexus-dbbaa"
	ForensicWALAddress = "4n6.y'all.forensics@stuffnthangz.go"
	Seq040SwarmHead    = "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18"
	maxSwarmBodyBytes  = 32 << 10
	maxSwarmNodes      = 256
)

type SwarmNodeTelemetry struct {
	NodeID        string   `json:"node_id"`
	HostType      string   `json:"host_type"`
	AssignedRoles []string `json:"assigned_roles"`
	Status        string   `json:"status"`
	LastHeartbeat int64    `json:"last_heartbeat"`
	PrevWALHash   string   `json:"prev_wal_hash"`
	CurrWALHash   string   `json:"curr_wal_hash"`
}

type SwarmResponse struct {
	EngineVersion    string               `json:"engine_version"`
	CoAdmin          string               `json:"co_admin_identity"`
	ForensicWAL      string               `json:"forensic_wal_sink"`
	ActiveSwarmNodes []SwarmNodeTelemetry `json:"active_swarm_nodes"`
	LedgerHead       string               `json:"ledger_head"`
	Status           string               `json:"status"`
}

type swarmStore struct {
	mu       sync.RWMutex
	lastHash string
	nodes    map[string]SwarmNodeTelemetry
}

func defaultSwarmNodes() map[string]SwarmNodeTelemetry {
	now := time.Now().Unix()
	return map[string]SwarmNodeTelemetry{
		"droid-debian-tensor-g5": {
			NodeID:        "droid-debian-tensor-g5",
			HostType:      "Edge Hardware Kernel (Tensor G5 aarch64)",
			AssignedRoles: []string{"HardwareRoot", "GCTLIngress", "PrometheusExporter"},
			Status:        "ACTIVE_VERIFIED",
			LastHeartbeat: now,
			PrevWALHash:   "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6",
			CurrWALHash:   Seq040SwarmHead,
		},
		"gcp-cloudshell-dbbaa": {
			NodeID:        "gcp-cloudshell-dbbaa",
			HostType:      "Cloud Backup Terminal (aegis-nexus-dbbaa)",
			AssignedRoles: []string{"CloudBackup", "WorkspaceMCPBridge", "ForensicMirror"},
			Status:        "ACTIVE_VERIFIED",
			LastHeartbeat: now,
			PrevWALHash:   Seq040SwarmHead,
			CurrWALHash:   "05ba8623b7e71fb33c2e176b5c00e12ff9539343cf29a43a0e1074eef7b5a86d",
		},
	}
}

var globalSwarmStore = &swarmStore{
	lastHash: Seq040SwarmHead,
	nodes:    defaultSwarmNodes(),
}

func cloneSwarmNode(n SwarmNodeTelemetry) SwarmNodeTelemetry {
	roles := make([]string, len(n.AssignedRoles))
	copy(roles, n.AssignedRoles)
	n.AssignedRoles = roles
	return n
}

func computeWALHash(prevHash string, payload []byte) string {
	h := sha256.New()
	h.Write([]byte(prevHash))
	h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}

func handleSwarmForensicsIngress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		globalSwarmStore.mu.RLock()
		nodesList := make([]SwarmNodeTelemetry, 0, len(globalSwarmStore.nodes))
		for _, node := range globalSwarmStore.nodes {
			nodesList = append(nodesList, cloneSwarmNode(node))
		}
		head := globalSwarmStore.lastHash
		globalSwarmStore.mu.RUnlock()

		sort.Slice(nodesList, func(i, j int) bool {
			return nodesList[i].NodeID < nodesList[j].NodeID
		})

		resp := SwarmResponse{
			EngineVersion:    SwarmEngineVersion,
			CoAdmin:          CoAdminIdentity,
			ForensicWAL:      ForensicWALAddress,
			ActiveSwarmNodes: nodesList,
			LedgerHead:       head,
			Status:           "MULTI_NODE_AGENT_SWARM_OPERATIONAL",
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(resp)

	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, maxSwarmBodyBytes)
		var input SwarmNodeTelemetry
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, `{"error":"invalid json payload"}`, http.StatusBadRequest)
			return
		}
		input.NodeID = strings.TrimSpace(input.NodeID)
		if input.NodeID == "" {
			http.Error(w, `{"error":"missing node_id"}`, http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(input.Status) == "" {
			input.Status = "ACTIVE_VERIFIED"
		}

		globalSwarmStore.mu.Lock()
		if _, exists := globalSwarmStore.nodes[input.NodeID]; !exists && len(globalSwarmStore.nodes) >= maxSwarmNodes {
			globalSwarmStore.mu.Unlock()
			http.Error(w, `{"error":"swarm node capacity reached"}`, http.StatusInsufficientStorage)
			return
		}
		input.LastHeartbeat = time.Now().Unix()
		input.PrevWALHash = globalSwarmStore.lastHash
		input.CurrWALHash = ""
		raw, _ := json.Marshal(input)
		input.CurrWALHash = computeWALHash(globalSwarmStore.lastHash, raw)
		globalSwarmStore.lastHash = input.CurrWALHash
		globalSwarmStore.nodes[input.NodeID] = cloneSwarmNode(input)
		prevHash := input.PrevWALHash
		currHash := input.CurrWALHash
		nodeID := input.NodeID
		globalSwarmStore.mu.Unlock()

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":        "HEARTBEAT_INGESTED",
			"node_id":       nodeID,
			"prev_wal_hash": prevHash,
			"curr_wal_hash": currHash,
		})

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}
