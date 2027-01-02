package main

import "testing"

func TestVerifyFloatingPointParity(t *testing.T) {
	if !VerifyFloatingPointParity() {
		t.Fatal("52-bit significand floating point parity check failed")
	}
}

func TestVerifyLedgerRootAnchor(t *testing.T) {
	if !VerifyLedgerRootAnchor(ExpectedLedgerRoot) {
		t.Fatal("Ledger root anchor verification failed")
	}
}
