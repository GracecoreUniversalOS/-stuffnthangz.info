package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func resetSwarmStore() {
	globalSwarmStore.mu.Lock()
	globalSwarmStore.lastHash = Seq040SwarmHead
	globalSwarmStore.nodes = defaultSwarmNodes()
	globalSwarmStore.mu.Unlock()
}

func TestHandleSwarmForensicsIngress(t *testing.T) {
	resetSwarmStore()

	// 1. GET returns deterministic NodeID-sorted nodes
	rec := httptest.NewRecorder()
	handleSwarmForensicsIngress(rec, httptest.NewRequest(http.MethodGet, "/api/swarm/forensics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET expected 200, got %d", rec.Code)
	}
	var resp SwarmResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(resp.ActiveSwarmNodes) < 2 {
		t.Fatalf("expected >= 2 nodes, got %d", len(resp.ActiveSwarmNodes))
	}
	if resp.ActiveSwarmNodes[0].NodeID >= resp.ActiveSwarmNodes[1].NodeID {
		t.Fatalf("nodes not deterministically sorted: %s vs %s", resp.ActiveSwarmNodes[0].NodeID, resp.ActiveSwarmNodes[1].NodeID)
	}

	// 2. POST ingests heartbeat and advances WAL hash chain
	payload := []byte(`{"node_id":"test-node-01","host_type":"Unit Test Node","assigned_roles":["TestRole"],"status":"ACTIVE_VERIFIED"}`)
	postRec := httptest.NewRecorder()
	handleSwarmForensicsIngress(postRec, httptest.NewRequest(http.MethodPost, "/api/swarm/forensics", bytes.NewReader(payload)))
	if postRec.Code != http.StatusOK {
		t.Fatalf("POST expected 200, got %d: %s", postRec.Code, postRec.Body.String())
	}
	var postResp map[string]string
	if err := json.Unmarshal(postRec.Body.Bytes(), &postResp); err != nil {
		t.Fatalf("invalid post json: %v", err)
	}
	if postResp["prev_wal_hash"] != Seq040SwarmHead || len(postResp["curr_wal_hash"]) != 64 {
		t.Fatalf("unexpected WAL hash chain: %+v", postResp)
	}

	// 3. Concurrent GET + POST passes -race cleanly
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			r := httptest.NewRecorder()
			handleSwarmForensicsIngress(r, httptest.NewRequest(http.MethodPost, "/api/swarm/forensics", bytes.NewReader(payload)))
			if r.Code != http.StatusOK {
				t.Errorf("concurrent POST got %d", r.Code)
			}
		}()
		go func() {
			defer wg.Done()
			r := httptest.NewRecorder()
			handleSwarmForensicsIngress(r, httptest.NewRequest(http.MethodGet, "/api/swarm/forensics", nil))
			if r.Code != http.StatusOK {
				t.Errorf("concurrent GET got %d", r.Code)
			}
		}()
	}
	wg.Wait()

	// 4. Reject missing node_id (400) and DELETE (405)
	badRec := httptest.NewRecorder()
	handleSwarmForensicsIngress(badRec, httptest.NewRequest(http.MethodPost, "/api/swarm/forensics", bytes.NewBufferString(`{"status":"OK"}`)))
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing node_id, got %d", badRec.Code)
	}

	delRec := httptest.NewRecorder()
	handleSwarmForensicsIngress(delRec, httptest.NewRequest(http.MethodDelete, "/api/swarm/forensics", nil))
	if delRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for DELETE, got %d", delRec.Code)
	}
}
