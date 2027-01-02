package main

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
)

const (
	CanonicalPCR0Root   = "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6"
	CanonicalSeq039Head = "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18"
	WallZeroTrapCode    = 79 // 0x4F Fail-Closed
)

type IntentContract struct {
	mu            sync.RWMutex
	NodeHandle    string `json:"node_handle"`
	Authority     string `json:"authority"`
	ContractURI   string `json:"contract_uri"`
	RootPCR0      string `json:"root_pcr0"`
	SeqHead       string `json:"seq_head"`
	AllowMutation bool   `json:"allow_mutation"` // Must ALWAYS be false
}

func NewIntentContract(nodeHandle, authority string) *IntentContract {
	return &IntentContract{
		NodeHandle:    nodeHandle,
		Authority:     authority,
		ContractURI:   "gracecore://lineage/seq039/" + CanonicalSeq039Head,
		RootPCR0:      CanonicalPCR0Root,
		SeqHead:       CanonicalSeq039Head,
		AllowMutation: false,
	}
}

// ReadOnlyIntrospect performs non-mutating verification against the canonical roots.
func (ic *IntentContract) ReadOnlyIntrospect() (bool, int) {
	ic.mu.RLock()
	defer ic.mu.RUnlock()

	if ic.AllowMutation {
		return false, WallZeroTrapCode
	}

	if ic.RootPCR0 != CanonicalPCR0Root || ic.SeqHead != CanonicalSeq039Head {
		return false, WallZeroTrapCode
	}

	return true, 0
}

// AttestationDigest returns the SHA-256 hex digest of the contract's canonical identity binding,
// or an empty string if read-only introspection fails closed.
func (ic *IntentContract) AttestationDigest() (string, int) {
	ic.mu.RLock()
	defer ic.mu.RUnlock()

	if ic.AllowMutation || ic.RootPCR0 != CanonicalPCR0Root || ic.SeqHead != CanonicalSeq039Head {
		return "", WallZeroTrapCode
	}

	h := sha256.New()
	h.Write([]byte(ic.NodeHandle + ":" + ic.RootPCR0 + ":" + ic.SeqHead))
	return hex.EncodeToString(h.Sum(nil)), 0
}
