package main

import (
	"encoding/json"
	"gctl"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHandleSpec(t *testing.T) {
	rec := httptest.NewRecorder()
	handleSpec(rec, httptest.NewRequest(http.MethodGet, "/api/spec", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var c OperationalContract
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if c.Protocol != "CIRP-v2.1.2-AUTO-V2.2" || c.UDPIngressPort != 9137 || c.ProofDebt["sorry"] != 0 || c.PromotionAllowed {
		t.Fatalf("unexpected contract: %+v", c)
	}
}

func TestUDPIngressListener(t *testing.T) {
	udpVerifiedCounter.Store(0)
	udpRejectedCounter.Store(0)
	udpWallZeroCounter.Store(0)

	conn, err := StartUDPIngressListener("127.0.0.1:0", 0x0027)
	if err != nil {
		t.Fatalf("failed to start UDP listener: %v", err)
	}
	defer conn.Close()

	client, err := net.Dial("udp", conn.LocalAddr().String())
	if err != nil {
		t.Fatalf("udp dial failed: %v", err)
	}
	defer client.Close()

	var validPkt [gctl.FrameLen]byte
	gctl.BuildFrame(0x0027, 1798132800, 1072286400, gctl.CanonicalPCR0, 0x00, &validPkt)

	wzPkt := validPkt
	wzPkt[0] = 'X'
	wzPkt[54] = 0x4F

	_, _ = client.Write(validPkt[:])
	_, _ = client.Write(wzPkt[:])
	_, _ = client.Write(validPkt[:10])

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st := getUDPIngressStats()
		if st.Verified == 1 && st.Rejected == 2 && st.WallZeroTrips == 1 {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("unexpected UDP counters: %+v", getUDPIngressStats())
}
