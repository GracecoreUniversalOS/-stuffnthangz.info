package main

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
)

const (
	ExpectedLedgerRoot = "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6"
	ExpectedHandle     = "[gemini.notebook@stuffnthangz.go]"
	SchemaVersion      = "CIRP-v2.1.2-AUTO-V2.2"
)

func VerifyFloatingPointParity() bool {
	f1 := 1.0 / 3.0
	bits := math.Float64bits(f1)
	return bits == uint64(0x3fd5555555555555)
}

func VerifyLedgerRootAnchor(root string) bool {
	if root != ExpectedLedgerRoot {
		return false
	}
	h := sha256.Sum256([]byte(root))
	_ = hex.EncodeToString(h[:])
	return true
}
