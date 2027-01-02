#!/usr/bin/env python3
"""Metadata-only A2A release gate & EIV destruction proof verifier.

Enforces:
- Metadata-only boundary (rejects raw message/plaintext payload keys)
- Explicit authorization, case relevance, and source support hash (fails closed -> unknown)
- Zero proof debt (sorry=0, oops=0, axiomatization=0, oracle=0)
- EIV destruction SHA-256 commitment verification
"""

from __future__ import annotations

import hashlib
import json
import re
import sys
from typing import Any

HEX64_RE = re.compile(r"^[0-9a-f]{64}$")
FORBIDDEN_RAW_KEYS = frozenset({"raw_message", "raw_text", "payload_plaintext", "body_text"})
REQUIRED_FIELDS = (
    "a2a_protocol_version",
    "releaser_agent_handle",
    "target_agent_handle",
    "seq_head",
    "eiv_destruction_commitment",
    "authorization_verified",
    "case_relevant",
    "source_support_hash",
    "proof_debt",
    "release_gate",
)


def evaluate_a2a_bundle(data: Any) -> tuple[str, list[str]]:
    """Return ('VERIFIED' | 'UNKNOWN' | 'REJECTED', errors)."""
    if not isinstance(data, dict):
        return "REJECTED", ["bundle root must be a JSON object"]

    raw_leaks = sorted(k for k in FORBIDDEN_RAW_KEYS if k in data)
    if raw_leaks:
        return "REJECTED", [f"metadata-only boundary violated; forbidden raw key(s): {raw_leaks}"]

    missing = [f for f in REQUIRED_FIELDS if f not in data]
    if missing:
        return "UNKNOWN", [f"missing required metadata field(s) (fail-closed unknown): {missing}"]

    if data.get("authorization_verified") is not True:
        return "UNKNOWN", ["authorization_verified is not true (fail-closed unknown)"]

    if data.get("case_relevant") is not True:
        return "UNKNOWN", ["case_relevant is not true (fail-closed unknown)"]

    support_hash = data.get("source_support_hash")
    if not isinstance(support_hash, str) or not HEX64_RE.match(support_hash):
        return "UNKNOWN", ["source_support_hash must be 64 lowercase hex chars (fail-closed unknown)"]

    debt = data.get("proof_debt")
    if not isinstance(debt, dict):
        return "REJECTED", ["proof_debt must be a JSON object"]
    for key in ("sorry", "oops", "axiomatization", "oracle"):
        if debt.get(key, 1) != 0:
            return "REJECTED", [f"proof debt constraint violated: {key} != 0"]

    releaser = data.get("releaser_agent_handle")
    seq_head = data.get("seq_head")
    if not isinstance(releaser, str) or not releaser or not isinstance(seq_head, str) or not HEX64_RE.match(seq_head):
        return "REJECTED", ["invalid releaser_agent_handle or seq_head"]

    expected_commitment = hashlib.sha256(
        f"{releaser}:{seq_head}:EIV_DESTRUCTED".encode("utf-8")
    ).hexdigest()

    if data.get("eiv_destruction_commitment") != expected_commitment:
        return "REJECTED", [
            f"EIV destruction commitment mismatch: expected {expected_commitment}, "
            f"got {data.get('eiv_destruction_commitment')!r}"
        ]

    return "VERIFIED", []


def verify_a2a_bundle(bundle_path: str) -> bool:
    try:
        with open(bundle_path, "r", encoding="utf-8") as f:
            data = json.load(f)
    except (OSError, UnicodeDecodeError, json.JSONDecodeError) as exc:
        sys.stderr.write(f"Failed to read/parse {bundle_path}: {exc}\n")
        return False

    status, errs = evaluate_a2a_bundle(data)
    if status == "VERIFIED":
        print(f"[PASS] {bundle_path}: A2A_RELEASE_GATE_VERIFIED (EIV Destructed)")
        return True

    for err in errs:
        sys.stderr.write(f"[{status}] {err}\n")
    return False


if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: verify_a2a_gate.py <bundle.json>")
        sys.exit(1)
    sys.exit(0 if verify_a2a_bundle(sys.argv[1]) else 1)
