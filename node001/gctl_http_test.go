package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"gctl"
	"net/http"
	"net/http/httptest"
	"testing"
)

var testCanonicalPCR0 = [32]byte{
	0x2e, 0xb5, 0xc1, 0xef, 0x19, 0x9c, 0xfb, 0xab,
	0xe0, 0x0b, 0x78, 0x9f, 0xa5, 0x4b, 0x6c, 0x45,
	0x32, 0x02, 0xfa, 0xf6, 0x7e, 0xff, 0x1d, 0x5d,
	0x50, 0x92, 0xc7, 0xc2, 0x75, 0xe7, 0x3c, 0xd6,
}

func TestGCTLVerifyHTTP(t *testing.T) {
	var pkt [gctl.FrameLen]byte
	gctl.BuildFrame(0x0027, 1798132800, 1072286400, testCanonicalPCR0, 0x00, &pkt)

	t.Run("Valid Hex Frame", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"frame_hex": hex.EncodeToString(pkt[:])})
		rec := httptest.NewRecorder()
		handleGCTLVerify(rec, httptest.NewRequest(http.MethodPost, "/api/gctl/verify", bytes.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var resp gctlVerifyResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || !resp.Valid || resp.Seq != "0x0027" || resp.EpochDelta != 725846400 {
			t.Fatalf("unexpected resp: %+v (err=%v)", resp, err)
		}
	})

	t.Run("Valid Base64 Frame", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"frame_base64": base64.StdEncoding.EncodeToString(pkt[:]), "expected_seq": 39})
		rec := httptest.NewRecorder()
		handleGCTLVerify(rec, httptest.NewRequest(http.MethodPost, "/api/gctl/verify", bytes.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("WallZero Precedence 422", func(t *testing.T) {
		bad := pkt
		bad[0] = 'X'
		bad[54] = 0x4F
		body, _ := json.Marshal(map[string]any{"frame_hex": hex.EncodeToString(bad[:])})
		rec := httptest.NewRecorder()
		handleGCTLVerify(rec, httptest.NewRequest(http.MethodPost, "/api/gctl/verify", bytes.NewReader(body)))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expected 422, got %d", rec.Code)
		}
		var resp gctlVerifyResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.Valid || resp.Code != "ERR_WALL_ZERO_STATUS" || !resp.WallZero {
			t.Fatalf("expected ERR_WALL_ZERO_STATUS, got %+v", resp)
		}
	})

	t.Run("Tampered PCR0 422", func(t *testing.T) {
		bad := pkt
		bad[22] ^= 0xFF
		body, _ := json.Marshal(map[string]any{"frame_hex": hex.EncodeToString(bad[:])})
		rec := httptest.NewRecorder()
		handleGCTLVerify(rec, httptest.NewRequest(http.MethodPost, "/api/gctl/verify", bytes.NewReader(body)))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expected 422, got %d", rec.Code)
		}
		var resp gctlVerifyResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.Code != "ERR_PCR0_MISMATCH" {
			t.Fatalf("expected ERR_PCR0_MISMATCH, got %+v", resp)
		}
	})

	t.Run("GET Rejected 405", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handleGCTLVerify(rec, httptest.NewRequest(http.MethodGet, "/api/gctl/verify", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected 405, got %d", rec.Code)
		}
	})
}
