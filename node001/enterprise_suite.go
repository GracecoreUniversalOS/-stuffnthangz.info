package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	EnterpriseSuiteVersion = "v2.2.0-COMMERCIAL"
	MasterPCR0Hex          = "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6"
	Seq039Head             = "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18"
	maxEnterpriseBodyBytes = 32 << 10
	maxEnterpriseEntries   = 256
)

type EnterpriseLedgerEntry struct {
	Seq             uint64 `json:"seq"`
	TxID            string `json:"tx_id"`
	PrevEntrySHA256 string `json:"prev_entry_sha256"`
	EntrySHA256     string `json:"entry_sha256"`
	AccountHandle   string `json:"account_handle"`
	AmountWAD       string `json:"amount_wad"`
	Currency        string `json:"currency"`
	TimestampUTC    string `json:"timestamp_utc"`
	PCR0Root        string `json:"pcr0_root"`
	Status          string `json:"status"`
}

type EnterpriseTxRequest struct {
	AccountHandle string `json:"account_handle"`
	AmountWAD     string `json:"amount_wad"`
	Currency      string `json:"currency"`
}

type EnterpriseSuiteResponse struct {
	SuiteVersion    string                  `json:"suite_version"`
	SubstrateHost   string                  `json:"substrate_host"`
	CoadminHandle   string                  `json:"coadmin_handle"`
	OrgNamespace    string                  `json:"org_namespace"`
	TxCount         uint64                  `json:"total_tx_count"`
	TotalSettledWAD string                  `json:"total_settled_wad"`
	LedgerChainHead string                  `json:"ledger_chain_head"`
	RecentLedger    []EnterpriseLedgerEntry `json:"recent_ledger"`
	Status          string                  `json:"status"`
}

type enterpriseLedgerStore struct {
	mu        sync.RWMutex
	txCount   uint64
	totalWAD  *big.Int
	chainHead string
	entries   []EnterpriseLedgerEntry
}

var enterpriseLedger = &enterpriseLedgerStore{
	totalWAD:  big.NewInt(0),
	chainHead: Seq039Head,
	entries:   make([]EnterpriseLedgerEntry, 0, 16),
}

func (s *enterpriseLedgerStore) snapshot() EnterpriseSuiteResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	recent := make([]EnterpriseLedgerEntry, len(s.entries))
	copy(recent, s.entries)

	orgNS := os.Getenv("GRACECORE_ORG_NAMESPACE")
	if orgNS == "" {
		orgNS = "GracecoreUniversalOS"
	}

	return EnterpriseSuiteResponse{
		SuiteVersion:    EnterpriseSuiteVersion,
		SubstrateHost:   "droid@debian (Tensor G5 aarch64)",
		CoadminHandle:   "coadmin_antigravity@stuffnthangz.go",
		OrgNamespace:    orgNS,
		TxCount:         s.txCount,
		TotalSettledWAD: s.totalWAD.String(),
		LedgerChainHead: s.chainHead,
		RecentLedger:    recent,
		Status:          "COMMERCIAL_LEDGER_READY_BIGINT_WAD",
	}
}

func (s *enterpriseLedgerStore) appendTx(accountHandle string, amount *big.Int, currency string) EnterpriseLedgerEntry {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.txCount++
	s.totalWAD.Add(s.totalWAD, amount)
	ts := time.Now().UTC().Format(time.RFC3339)

	canonical := fmt.Sprintf(
		`{"account_handle":%q,"amount_wad":%q,"currency":%q,"pcr0_root":%q,"prev_entry_sha256":%q,"seq":%d,"timestamp_utc":%q}`,
		accountHandle, amount.String(), currency, MasterPCR0Hex, s.chainHead, s.txCount, ts,
	)
	sum := sha256.Sum256([]byte(canonical))
	entryHash := hex.EncodeToString(sum[:])

	entry := EnterpriseLedgerEntry{
		Seq:             s.txCount,
		TxID:            "TX-" + entryHash[:16],
		PrevEntrySHA256: s.chainHead,
		EntrySHA256:     entryHash,
		AccountHandle:   accountHandle,
		AmountWAD:       amount.String(),
		Currency:        currency,
		TimestampUTC:    ts,
		PCR0Root:        MasterPCR0Hex,
		Status:          "SETTLED_ZERO_DRIFT",
	}

	s.chainHead = entryHash
	if len(s.entries) >= maxEnterpriseEntries {
		s.entries = s.entries[1:]
	}
	s.entries = append(s.entries, entry)
	return entry
}

func handleEnterpriseBilling(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(enterpriseLedger.snapshot())
		return

	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, maxEnterpriseBodyBytes)
		var req EnterpriseTxRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid json payload"}`, http.StatusBadRequest)
			return
		}
		account := strings.TrimSpace(req.AccountHandle)
		if account == "" {
			account = "ansun@stuffnthangz.info"
		}
		currency := strings.TrimSpace(req.Currency)
		if currency == "" {
			currency = "USD_WAD"
		}
		amt, ok := new(big.Int).SetString(strings.TrimSpace(req.AmountWAD), 10)
		if !ok || amt.Sign() <= 0 {
			http.Error(w, `{"error":"amount_wad must be a positive base-10 integer string"}`, http.StatusUnprocessableEntity)
			return
		}
		enterpriseLedger.appendTx(account, amt, currency)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(enterpriseLedger.snapshot())
		return

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}
