#!/usr/bin/env python3
"""Offline zero-dependency verifier for GraceCore Dual-Physical Co-Admin Quorum bundles.

Verifies:
- No duplicate JSON keys (RFC 8785 / WZ-SCHEMA-001 hygiene)
- Distinct human principals (Co-Admin #1 SHIVA_0x186 + Co-Admin #2 Jason Allen Perry)
- Zero proof debt across all four Isabelle axes (sorry, oops, oracle, axiomatization)
- Fail-closed promotion_allowed=False and WallZero exit code 79 (0x4F)
- Master PCR0, t0 genesis JCS SHA-256, and zero-not-null (0 != Ø) invariants
- Deterministic RFC 8785 JCS SHA-256 commitment parity with node001/coadmin_quorum.go
"""

from __future__ import annotations

import hashlib
import json
import pathlib
import sys
from typing import Any

EXPECTED_MASTER_PCR0 = "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6"
EXPECTED_T0_GENESIS_SHA256 = "d313e38b79bf4ced0d674fe0e516a065dbdb8640e4ee93690d31ffde75bd825c"
EXPECTED_PREV_SEQ_HEAD = "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18"
EXPECTED_COADMIN1_EMAIL = "ansunperrycomm@gmail.com"
EXPECTED_COADMIN2_EMAIL = "jasonallenperry@gmail.com"
EXPECTED_WALL_ZERO_CODE = 79


def _reject_duplicate_keys(pairs: list[tuple[str, Any]]) -> dict[str, Any]:
    out: dict[str, Any] = {}
    for k, v in pairs:
        if k in out:
            raise ValueError(f"duplicate JSON key detected: {k!r}")
        out[k] = v
    return out


def load_strict_json(raw_text: str) -> Any:
    return json.loads(raw_text, object_pairs_hook=_reject_duplicate_keys)


def canonical_jcs_bytes(obj: dict[str, Any]) -> bytes:
    return json.dumps(obj, sort_keys=True, separators=(",", ":"), ensure_ascii=False).encode("utf-8")


def compute_quorum_commitment(quorum_payload: dict[str, Any]) -> tuple[str, int]:
    raw = canonical_jcs_bytes(quorum_payload)
    return hashlib.sha256(raw).hexdigest(), len(raw)


def verify_coadmin_quorum_bundle(bundle: dict[str, Any]) -> list[str]:
    errors: list[str] = []
    if not isinstance(bundle, dict):
        return ["bundle root must be a JSON object"]

    if bundle.get("status") != "DUAL_PHYSICAL_QUORUM_VERIFIED_READONLY":
        errors.append(f"unexpected status: {bundle.get('status')!r}")

    if bundle.get("read_only") is not True:
        errors.append("bundle must declare read_only=true")

    quorum = bundle.get("quorum")
    if not isinstance(quorum, dict):
        return errors + ["missing or invalid 'quorum' object"]

    c1 = quorum.get("co_admin_1")
    c2 = quorum.get("co_admin_2")
    if not isinstance(c1, dict) or not isinstance(c2, dict):
        errors.append("co_admin_1 and co_admin_2 must both be objects")
    else:
        if c1.get("authority") != "SHIVA_0x186":
            errors.append(f"co_admin_1 authority mismatch: {c1.get('authority')!r}")
        if c1.get("email") != EXPECTED_COADMIN1_EMAIL:
            errors.append(f"co_admin_1 email mismatch: {c1.get('email')!r}")
        if c1.get("role") != "ROLE_AUTHORITY":
            errors.append(f"co_admin_1 role mismatch: {c1.get('role')!r}")

        if c2.get("email") != EXPECTED_COADMIN2_EMAIL:
            errors.append(f"co_admin_2 email mismatch: {c2.get('email')!r}")
        if c2.get("role") != "ROLE_COADMIN_PHYSICAL_2":
            errors.append(f"co_admin_2 role mismatch: {c2.get('role')!r}")
        if not c2.get("handle"):
            errors.append("co_admin_2 handle missing")

        if c1.get("email") == c2.get("email") or c1.get("handle") == c2.get("handle"):
            errors.append("co_admin_1 and co_admin_2 must be distinct physical principals")

    if quorum.get("quorum_policy") != "DUAL_PHYSICAL_2_OF_2":
        errors.append(f"quorum_policy mismatch: {quorum.get('quorum_policy')!r}")

    if quorum.get("promotion_allowed") is not False:
        errors.append("promotion_allowed must remain false (fail-closed)")

    if quorum.get("wall_zero_code") != EXPECTED_WALL_ZERO_CODE:
        errors.append(f"wall_zero_code must be {EXPECTED_WALL_ZERO_CODE}")

    if quorum.get("master_pcr0_hex") != EXPECTED_MASTER_PCR0:
        errors.append("master_pcr0_hex mismatch")

    if quorum.get("t0_genesis_jcs_sha256") != EXPECTED_T0_GENESIS_SHA256:
        errors.append("t0_genesis_jcs_sha256 mismatch")

    if quorum.get("prev_seq_head") != EXPECTED_PREV_SEQ_HEAD:
        errors.append("prev_seq_head mismatch")

    if quorum.get("zero_not_null_invariant") != "0 != Ø":
        errors.append("zero_not_null_invariant must be '0 != Ø'")

    pd = quorum.get("proof_debt")
    if pd != {"axiomatization": 0, "oops": 0, "oracle": 0, "sorry": 0}:
        errors.append(f"proof_debt must be all-zero across 4 axes, got {pd!r}")

    expected_commit, expected_len = compute_quorum_commitment(quorum)
    if bundle.get("quorum_commitment_sha256") != expected_commit:
        errors.append(
            f"quorum_commitment_sha256 mismatch: expected {expected_commit}, got {bundle.get('quorum_commitment_sha256')!r}"
        )
    if bundle.get("canonical_bytes_len") != expected_len:
        errors.append(
            f"canonical_bytes_len mismatch: expected {expected_len}, got {bundle.get('canonical_bytes_len')!r}"
        )

    return errors


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print("Usage: verify_coadmin_quorum.py <quorum_bundle.json>", file=sys.stderr)
        return 2
    path = pathlib.Path(argv[1])
    try:
        bundle = load_strict_json(path.read_text(encoding="utf-8"))
    except Exception as exc:
        print(f"[FAIL] {path}: parse error: {exc}", file=sys.stderr)
        return 1

    errors = verify_coadmin_quorum_bundle(bundle)
    if errors:
        print(f"[FAIL] {path}:", file=sys.stderr)
        for err in errors:
            print(f"  - {err}", file=sys.stderr)
        return 1

    print(
        f"[PASS] {path}: COADMIN_QUORUM_VERIFIED "
        f"(policy={bundle['quorum']['quorum_policy']}, "
        f"co_admin_2={bundle['quorum']['co_admin_2']['email']}, "
        f"commitment={bundle['quorum_commitment_sha256'][:16]}...)"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
