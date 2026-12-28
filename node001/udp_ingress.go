package main

import (
	"errors"
	"gctl"
	"log"
	"net"
	"sync/atomic"
)

type UDPIngressStats struct {
	Addr          string `json:"addr"`
	Active        bool   `json:"active"`
	Verified      uint64 `json:"verified"`
	Rejected      uint64 `json:"rejected"`
	WallZeroTrips uint64 `json:"wallzero_trips"`
}

var (
	udpAddrValue       atomic.Value
	udpActiveFlag      atomic.Bool
	udpVerifiedCounter atomic.Uint64
	udpRejectedCounter atomic.Uint64
	udpWallZeroCounter atomic.Uint64
)

func getUDPIngressStats() UDPIngressStats {
	addr, _ := udpAddrValue.Load().(string)
	if addr == "" {
		addr = "127.0.0.1:9137"
	}
	return UDPIngressStats{
		Addr:          addr,
		Active:        udpActiveFlag.Load(),
		Verified:      udpVerifiedCounter.Load(),
		Rejected:      udpRejectedCounter.Load(),
		WallZeroTrips: udpWallZeroCounter.Load(),
	}
}

func StartUDPIngressListener(addr string, expectedSeq uint16) (*net.UDPConn, error) {
	laddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		return nil, err
	}

	boundAddr := conn.LocalAddr().String()
	udpAddrValue.Store(boundAddr)
	udpActiveFlag.Store(true)
	log.Printf("[✓] UDP Ingress Listener active on %s (Seq #%03d / 0x%04x)", boundAddr, expectedSeq, expectedSeq)

	go func() {
		defer func() {
			udpActiveFlag.Store(false)
			_ = conn.Close()
		}()
		buf := make([]byte, 2048)
		var frame gctl.GCTLFrame

		for {
			n, _, err := conn.ReadFromUDP(buf)
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return
				}
				continue
			}

			if err := gctl.ParseFrame(buf[:n], expectedSeq, &frame); err == nil {
				udpVerifiedCounter.Add(1)
			} else {
				udpRejectedCounter.Add(1)
				if errors.Is(err, gctl.ErrWallZeroStatus) {
					udpWallZeroCounter.Add(1)
				}
			}
		}
	}()

	return conn, nil
}
