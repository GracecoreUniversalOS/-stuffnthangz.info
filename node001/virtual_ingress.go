package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

const (
	maxVirtualBodyBytes = 64 << 10
	maxVirtualQueueLen  = 256
)

type VirtualCommandRequest struct {
	Command   string `json:"command"`
	VirtualID string `json:"virtual_id"`
	Timestamp int64  `json:"timestamp"`
}

type VirtualCommandResponse struct {
	Status     string `json:"status"`
	ExecResult string `json:"exec_result"`
	SeqID      string `json:"seq_id"`
	PCR0       string `json:"pcr0"`
}

var (
	virtMutex sync.Mutex
	virtQueue []VirtualCommandRequest
)

func handleVirtualCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxVirtualBodyBytes)
	var req VirtualCommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid virtual command format", http.StatusBadRequest)
		return
	}

	virtMutex.Lock()
	if len(virtQueue) >= maxVirtualQueueLen {
		virtQueue = virtQueue[1:]
	}
	virtQueue = append(virtQueue, req)
	virtMutex.Unlock()

	resp := VirtualCommandResponse{
		Status:     "VIRTUAL_COMMAND_INGESTED",
		ExecResult: fmt.Sprintf("Command '%s' dispatched to virtual pty buffer", req.Command),
		SeqID:      "0x0027",
		PCR0:       "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6",
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
