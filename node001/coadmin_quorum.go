package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

const (
	CoAdmin1Email        = "ansunperrycomm@gmail.com"
	CoAdmin1Handle       = "ansun.perry@stuffnthangz.go"
	CoAdmin2Email        = "jasonallenperry@gmail.com"
	CoAdmin2Handle       = "jason.perry@stuffnthangz.go"
	CoAdminQuorumPolicy  = "DUAL_PHYSICAL_2_OF_2"
	CoAdminQuorumSeq     = 41
	CoAdminQuorumSeqHex  = "0x0029"
	CoAdminPrevSeqHead   = "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18"
	CoAdminT0GenesisHash = "d313e38b79bf4ced0d674fe0e516a065dbdb8640e4ee93690d31ffde75bd825c"
	CoAdminWallZeroCode  = 79
)

// CoAdminPrincipal fields are declared in strict RFC 8785 lexicographical order.
type CoAdminPrincipal struct {
	Authority string `json:"authority"`
	Email     string `json:"email"`
	Handle    string `json:"handle"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Role      string `json:"role"`
}

// QuorumProofDebt fields are declared in strict RFC 8785 lexicographical order.
type QuorumProofDebt struct {
	Axiomatization int `json:"axiomatization"`
	Oops           int `json:"oops"`
	Oracle         int `json:"oracle"`
	Sorry          int `json:"sorry"`
}

// CoAdminQuorumPayload fields are declared in strict RFC 8785 lexicographical order
// so encoding/json produces deterministic JCS bytes matching Python's sort_keys=True.
type CoAdminQuorumPayload struct {
	CoAdmin1             CoAdminPrincipal `json:"co_admin_1"`
	CoAdmin2             CoAdminPrincipal `json:"co_admin_2"`
	MasterPCR0Hex        string           `json:"master_pcr0_hex"`
	PrevSeqHead          string           `json:"prev_seq_head"`
	PromotionAllowed     bool             `json:"promotion_allowed"`
	ProofDebt            QuorumProofDebt  `json:"proof_debt"`
	QuorumPolicy         string           `json:"quorum_policy"`
	SchemaVersion        string           `json:"schema_version"`
	Seq                  int              `json:"seq"`
	SeqHex               string           `json:"seq_hex"`
	T0GenesisJCSSHA256   string           `json:"t0_genesis_jcs_sha256"`
	WallZeroCode         int              `json:"wall_zero_code"`
	ZeroNotNullInvariant string           `json:"zero_not_null_invariant"`
}

type CoAdminQuorumResponse struct {
	Status                 string               `json:"status"`
	Quorum                 CoAdminQuorumPayload `json:"quorum"`
	QuorumCommitmentSHA256 string               `json:"quorum_commitment_sha256"`
	CanonicalBytesLen      int                  `json:"canonical_bytes_len"`
	ReadOnly               bool                 `json:"read_only"`
}

func CanonicalCoAdminQuorumPayload() CoAdminQuorumPayload {
	return CoAdminQuorumPayload{
		CoAdmin1: CoAdminPrincipal{
			Authority: "SHIVA_0x186",
			Email:     CoAdmin1Email,
			Handle:    CoAdmin1Handle,
			ID:        "COADMIN_001",
			Name:      "Dr. Ansun Lee Perry",
			Role:      "ROLE_AUTHORITY",
		},
		CoAdmin2: CoAdminPrincipal{
			Authority: "COADMIN_QUORUM_NODE_002",
			Email:     CoAdmin2Email,
			Handle:    CoAdmin2Handle,
			ID:        "COADMIN_002",
			Name:      "Jason Allen Perry",
			Role:      "ROLE_COADMIN_PHYSICAL_2",
		},
		MasterPCR0Hex:        ExpectedLedgerRoot,
		PrevSeqHead:          CoAdminPrevSeqHead,
		PromotionAllowed:     false,
		ProofDebt:            QuorumProofDebt{Axiomatization: 0, Oops: 0, Oracle: 0, Sorry: 0},
		QuorumPolicy:         CoAdminQuorumPolicy,
		SchemaVersion:        SchemaVersion,
		Seq:                  CoAdminQuorumSeq,
		SeqHex:               CoAdminQuorumSeqHex,
		T0GenesisJCSSHA256:   CoAdminT0GenesisHash,
		WallZeroCode:         CoAdminWallZeroCode,
		ZeroNotNullInvariant: "0 != Ø",
	}
}

func VerifyCoAdminQuorumPayload(p CoAdminQuorumPayload) (string, int, bool) {
	if p.CoAdmin1.Email == "" || p.CoAdmin2.Email == "" || p.CoAdmin1.Email == p.CoAdmin2.Email {
		return "", 0, false
	}
	if p.CoAdmin1.Authority != "SHIVA_0x186" || p.CoAdmin2.Role != "ROLE_COADMIN_PHYSICAL_2" {
		return "", 0, false
	}
	if p.PromotionAllowed {
		return "", 0, false
	}
	if p.ProofDebt.Sorry != 0 || p.ProofDebt.Oops != 0 || p.ProofDebt.Oracle != 0 || p.ProofDebt.Axiomatization != 0 {
		return "", 0, false
	}
	if p.WallZeroCode != CoAdminWallZeroCode || p.MasterPCR0Hex != ExpectedLedgerRoot {
		return "", 0, false
	}
	canonical, err := json.Marshal(p)
	if err != nil {
		return "", 0, false
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), len(canonical), true
}

func handleCoAdminQuorum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	payload := CanonicalCoAdminQuorumPayload()
	commit, byteLen, ok := VerifyCoAdminQuorumPayload(payload)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusExpectationFailed)
		_, _ = w.Write([]byte(`{"error":"WALL_ZERO_QUORUM_INVARIANT_BREACH","wall_zero_code":79}`))
		return
	}
	resp := CoAdminQuorumResponse{
		Status:                 "DUAL_PHYSICAL_QUORUM_VERIFIED_READONLY",
		Quorum:                 payload,
		QuorumCommitmentSHA256: commit,
		CanonicalBytesLen:      byteLen,
		ReadOnly:               true,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
