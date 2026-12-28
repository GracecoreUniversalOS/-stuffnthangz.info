package main

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"gctl"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
)

const defaultExpectedSeq uint16 = 0x0027

type GCTLStats struct {
	Route         string `json:"route"`
	Verified      uint64 `json:"verified"`
	Rejected      uint64 `json:"rejected"`
	WallZeroTrips uint64 `json:"wallzero_trips"`
}

var (
	gctlVerifiedCount atomic.Uint64
	gctlRejectedCount atomic.Uint64
	gctlWallZeroCount atomic.Uint64
)

func getGCTLStats() GCTLStats {
	return GCTLStats{
		Route:         "/api/gctl/verify",
		Verified:      gctlVerifiedCount.Load(),
		Rejected:      gctlRejectedCount.Load(),
		WallZeroTrips: gctlWallZeroCount.Load(),
	}
}

type gctlVerifyRequest struct {
	FrameHex    string  `json:"frame_hex"`
	FrameBase64 string  `json:"frame_base64"`
	ExpectedSeq *uint16 `json:"expected_seq,omitempty"`
}

type gctlVerifyResponse struct {
	Valid       bool   `json:"valid"`
	Code        string `json:"code"`
	Error       string `json:"error,omitempty"`
	WallZero    bool   `json:"wallzero,omitempty"`
	Seq         string `json:"seq,omitempty"`
	UnixTS      int64  `json:"unix_ts,omitempty"`
	Epoch1993TS int64  `json:"epoch1993_ts,omitempty"`
	EpochDelta  int64  `json:"epoch_delta,omitempty"`
	PCR0        string `json:"pcr0,omitempty"`
	StatusFlag  uint8  `json:"status_flag"`
}

func gctlErrCode(err error) string {
	switch {
	case errors.Is(err, gctl.ErrFrameLen):
		return "ERR_FRAME_LEN"
	case errors.Is(err, gctl.ErrWallZeroStatus):
		return "ERR_WALL_ZERO_STATUS"
	case errors.Is(err, gctl.ErrMagic):
		return "ERR_MAGIC"
	case errors.Is(err, gctl.ErrSeqMismatch):
		return "ERR_SEQ_MISMATCH"
	case errors.Is(err, gctl.ErrChronosDrift):
		return "ERR_CHRONOS_DRIFT"
	case errors.Is(err, gctl.ErrPCR0Mismatch):
		return "ERR_PCR0_MISMATCH"
	default:
		return "ERR_UNKNOWN"
	}
}

func handleGCTLVerify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(gctlVerifyResponse{
			Valid: false,
			Code:  "ERR_METHOD_NOT_ALLOWED",
			Error: "use POST with JSON {frame_hex|frame_base64, expected_seq?}",
		})
		return
	}

	var req gctlVerifyRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(gctlVerifyResponse{
			Valid: false,
			Code:  "ERR_BAD_JSON",
			Error: fmt.Sprintf("invalid JSON body: %v", err),
		})
		return
	}

	var raw []byte
	var err error
	switch {
	case strings.TrimSpace(req.FrameHex) != "":
		clean := strings.TrimPrefix(strings.TrimSpace(req.FrameHex), "0x")
		raw, err = hex.DecodeString(clean)
	case strings.TrimSpace(req.FrameBase64) != "":
		raw, err = base64.StdEncoding.DecodeString(strings.TrimSpace(req.FrameBase64))
	default:
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(gctlVerifyResponse{
			Valid: false,
			Code:  "ERR_MISSING_FRAME",
			Error: "provide frame_hex or frame_base64",
		})
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(gctlVerifyResponse{
			Valid: false,
			Code:  "ERR_DECODE",
			Error: fmt.Sprintf("frame decode failed: %v", err),
		})
		return
	}

	expectedSeq := defaultExpectedSeq
	if req.ExpectedSeq != nil {
		expectedSeq = *req.ExpectedSeq
	}

	var frame gctl.GCTLFrame
	if err := gctl.ParseFrame(raw, expectedSeq, &frame); err != nil {
		gctlRejectedCount.Add(1)
		isWZ := errors.Is(err, gctl.ErrWallZeroStatus)
		if isWZ {
			gctlWallZeroCount.Add(1)
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(gctlVerifyResponse{
			Valid:    false,
			Code:     gctlErrCode(err),
			Error:    err.Error(),
			WallZero: isWZ,
		})
		return
	}

	gctlVerifiedCount.Add(1)
	_ = json.NewEncoder(w).Encode(gctlVerifyResponse{
		Valid:       true,
		Code:        "OK",
		Seq:         fmt.Sprintf("0x%04x", frame.Sequence),
		UnixTS:      frame.UnixTS,
		Epoch1993TS: frame.Epoch1993TS,
		EpochDelta:  frame.UnixTS - frame.Epoch1993TS,
		PCR0:        hex.EncodeToString(frame.PCR0[:]),
		StatusFlag:  frame.StatusFlag,
	})
}
