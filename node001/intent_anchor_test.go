package main

import "testing"

func TestIntentAnchorZeroDrift(t *testing.T) {
	contract := NewIntentContract("[gemini.notebook@stuffnthangz.go]", "SHIVA_0x186")

	valid, exitCode := contract.ReadOnlyIntrospect()
	if !valid || exitCode != 0 {
		t.Fatalf("expected valid read-only introspection, got valid=%v, exitCode=%d", valid, exitCode)
	}

	digest, exitCode := contract.AttestationDigest()
	if exitCode != 0 || len(digest) != 64 {
		t.Fatalf("expected 64-hex attestation digest with exitCode=0, got len=%d, exitCode=%d", len(digest), exitCode)
	}

	// Verify fail-closed behavior on unauthorized mutation attempt.
	contract.AllowMutation = true
	valid, exitCode = contract.ReadOnlyIntrospect()
	if valid || exitCode != WallZeroTrapCode {
		t.Fatalf("expected fail-closed WallZero (%d) on AllowMutation=true, got valid=%v, exitCode=%d", WallZeroTrapCode, valid, exitCode)
	}

	// Verify fail-closed behavior on PCR0 drift.
	contract.AllowMutation = false
	contract.RootPCR0 = "0000000000000000000000000000000000000000000000000000000000000000"
	valid, exitCode = contract.ReadOnlyIntrospect()
	if valid || exitCode != WallZeroTrapCode {
		t.Fatalf("expected fail-closed WallZero (%d) on RootPCR0 drift, got valid=%v, exitCode=%d", WallZeroTrapCode, valid, exitCode)
	}
}
