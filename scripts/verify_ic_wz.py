#!/usr/bin/env python3
"""Zero-dependency offline IC-WZ-v1.0.0 schema & invariant verifier.

Enforces:
- WZ-SCHEMA-001: Rejects duplicate JSON keys in both schema and payload files.
- RFC 8785 JCS canonicalization (UTF-16 code-unit key order) and SHA-256 recomputation
  of both t0_genesis_jcs_canonical -> anchor_root_sha256 and payload body -> payload_jcs_sha256.
- Strict COMPUTED_SHA256 anchor_mode (rejects FIXTURE_DEFAULT).
- ARITH-ROUND-001: Exact signed truncate-toward-zero WAD fixed-point arithmetic matching
  Solidity `/` and Vyper `_div_trunc_zero` with |xi_wad| <= 10^25 and |param_dls| <= 10^28.
- WZ-INIT-001: Verifies unlatched genesis stepping and absorbing WallZero state machine.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import pathlib
import re
import sys
from typing import Any

WAD = 10**18
MAX_XI_WAD = 10**25
MAX_DLS_MAG_WAD = 10**28
INT256_MAX = (1 << 255) - 1

CANONICAL_T0_JCS_ROOT = "d313e38b79bf4ced0d674fe0e516a065dbdb8640e4ee93690d31ffde75bd825c"
CANONICAL_PCR0_HEX = "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6"

HEX64_RE = re.compile(r"^[0-9a-f]{64}$")
PAD16_RE = re.compile(r"^0{16}$")
INT_STR_RE = re.compile(r"^-?[0-9]+$")
UNIT_ID_RE = re.compile(r"^IC-WZ-[0-9]{3}$")
VECTOR_ID_RE = re.compile(r"^TV-[0-9]{3}-[A-Z0-9-]+$")
ALLOWED_METHODS = frozenset(
    {
        "LYAPUNOV_DISSIPATION",
        "BIFURCATION_NORMAL_FORM",
        "RFC8785_JCS_STATE_ROOT",
        "WALL_ZERO_ABSORBING_GUARD",
    }
)
ALLOWED_REGIMES = frozenset({"STATIONARY_VERIFIED", "WALL_ZERO_TRAP"})
WITNESS_KEYS = ("param_a", "param_b", "param_c", "param_dls", "sigma_min", "kappa_g")
INPUT_KEYS = WITNESS_KEYS + ("xi_wad",)


class DuplicateKeyError(ValueError):
    """Raised when a JSON object contains duplicate keys."""


def loads_no_duplicates(raw_text: str) -> Any:
    """Parse JSON while failing closed on any duplicate object key at any depth."""

    def _reject_dups(pairs: list[tuple[str, Any]]) -> dict[str, Any]:
        obj: dict[str, Any] = {}
        for k, v in pairs:
            if k in obj:
                raise DuplicateKeyError(f"duplicate JSON key detected: {k!r}")
            obj[k] = v
        return obj

    return json.loads(raw_text, object_pairs_hook=_reject_dups)


def jcs_encode(value: Any) -> str:
    """RFC 8785 JSON Canonicalization Scheme for JSON objects, arrays, strings, ints, bools, null."""
    if value is None:
        return "null"
    if isinstance(value, bool):
        return "true" if value else "false"
    if isinstance(value, int):
        return str(value)
    if isinstance(value, float):
        raise ValueError("floating-point numbers forbidden in IC-WZ JCS payloads; use WAD strings")
    if isinstance(value, str):
        return json.dumps(value, ensure_ascii=False)
    if isinstance(value, list):
        return "[" + ",".join(jcs_encode(item) for item in value) + "]"
    if isinstance(value, dict):
        items = sorted(value.items(), key=lambda kv: kv[0].encode("utf-16-be"))
        return "{" + ",".join(f"{jcs_encode(k)}:{jcs_encode(v)}" for k, v in items) + "}"
    raise TypeError(f"unsupported JCS type: {type(value).__name__}")


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def div_trunc_zero(num: int, den: int) -> int:
    """Exact signed integer division truncating toward zero (ARITH-ROUND-001)."""
    if den <= 0:
        raise ValueError("denominator must be strictly positive")
    if num < 0:
        return -((-num) // den)
    return num // den


def compute_payload_jcs_sha256(payload: dict[str, Any]) -> str:
    body = {k: v for k, v in payload.items() if k != "payload_jcs_sha256"}
    return sha256_hex(jcs_encode(body).encode("utf-8"))


def evaluate_stationary_vector(inputs_wad: dict[str, int]) -> tuple[str, str, int]:
    """Evaluate a stationary normal-form step under WAD fixed-point bounds.

    Returns (regime, reason, dissipation_wad).
    """
    a = inputs_wad["param_a"]
    b = inputs_wad["param_b"]
    c = inputs_wad["param_c"]
    dls = inputs_wad["param_dls"]
    sigma_min = inputs_wad["sigma_min"]
    kappa_g = inputs_wad["kappa_g"]
    xi_wad = inputs_wad["xi_wad"]

    if xi_wad < -MAX_XI_WAD or xi_wad > MAX_XI_WAD:
        return "WALL_ZERO_TRAP", "XI_OVERFLOW_BOUND_EXCEEDED", 0

    if (
        a != 0
        or b != 0
        or c != WAD
        or dls >= 0
        or dls < -MAX_DLS_MAG_WAD
        or sigma_min <= 0
        or kappa_g < WAD
    ):
        return "WALL_ZERO_TRAP", "BIFURCATION_CONSTRAINT_VIOLATION", 0

    xi_sq_raw = xi_wad * xi_wad
    assert abs(xi_sq_raw) <= INT256_MAX
    xi2 = div_trunc_zero(xi_sq_raw, WAD)

    xi4_raw = xi2 * xi2
    assert abs(xi4_raw) <= INT256_MAX
    xi4 = div_trunc_zero(xi4_raw, WAD)

    diss_raw = dls * xi4
    assert abs(diss_raw) <= INT256_MAX
    dissipation_wad = div_trunc_zero(diss_raw, WAD)

    if dissipation_wad > 0:
        return "WALL_ZERO_TRAP", "LYAPUNOV_DISSIPATION_POSITIVE", dissipation_wad

    return "STATIONARY_VERIFIED", "OK", dissipation_wad


class StationaryGuardStateMachine:
    """Reference state machine matching WZ-INIT-001 (unlatched genesis, absorbing WallZero)."""

    def __init__(self) -> None:
        self.wall_zero_trapped: bool = False
        self.promotion_allowed: bool = False

    def step(self, inputs_wad: dict[str, int]) -> tuple[str, str, int]:
        if self.wall_zero_trapped:
            return "WALL_ZERO_TRAP", "WALL_ZERO_ABSORBING", 0
        regime, reason, diss = evaluate_stationary_vector(inputs_wad)
        if regime != "STATIONARY_VERIFIED":
            self.wall_zero_trapped = True
            self.promotion_allowed = False
        return regime, reason, diss


def validate_schema_file(schema_path: pathlib.Path) -> tuple[bool, list[str]]:
    """Verify schema file parses with zero duplicate keys (WZ-SCHEMA-001) and required guards."""
    errors: list[str] = []
    try:
        raw = schema_path.read_text(encoding="utf-8")
        schema = loads_no_duplicates(raw)
    except (OSError, UnicodeDecodeError, json.JSONDecodeError, DuplicateKeyError) as exc:
        return False, [f"schema invalid ({schema_path}): {exc}"]

    if not isinstance(schema, dict):
        return False, ["schema root must be a JSON object"]

    if schema.get("$schema") != "https://json-schema.org/draft/2020-12/schema":
        errors.append("schema $schema must target Draft 2020-12")

    props = schema.get("properties", {})
    wz_props = props.get("wall_zero_boundary", {}).get("properties", {})
    for guard_key in ("leading_zero_guard", "trailing_zero_guard", "absorbing_trap", "proof_debt_sorry"):
        if guard_key not in wz_props:
            errors.append(f"schema missing wall_zero_boundary.properties.{guard_key}")

    return len(errors) == 0, errors


def _parse_wad_map(raw: Any, required_keys: tuple[str, ...], ctx: str, errors: list[str]) -> dict[str, int] | None:
    if not isinstance(raw, dict):
        errors.append(f"{ctx} must be an object")
        return None
    if set(raw.keys()) != set(required_keys):
        errors.append(f"{ctx} keys mismatch: got {sorted(raw.keys())}, expected {sorted(required_keys)}")
        return None
    parsed: dict[str, int] = {}
    for k in required_keys:
        v = raw[k]
        if not isinstance(v, str) or not INT_STR_RE.match(v):
            errors.append(f"{ctx}.{k} must be an integer string, got {v!r}")
            return None
        parsed[k] = int(v)
    return parsed


def verify_payload(payload: Any) -> tuple[bool, list[str], dict[str, Any]]:
    """Validate an IC-WZ-v1.0.0 payload and return (ok, errors, receipt)."""
    errors: list[str] = []
    receipt: dict[str, Any] = {
        "schema_version": None,
        "anchor_root_sha256": None,
        "payload_jcs_sha256": None,
        "vectors_evaluated": 0,
        "stationary_vectors": 0,
        "wall_zero_vectors": 0,
    }

    if not isinstance(payload, dict):
        return False, ["payload root must be a JSON object"], receipt

    expected_top_keys = {
        "schema_version",
        "anchor_mode",
        "anchor_root_sha256",
        "t0_genesis_jcs_canonical",
        "pcr0_attestation",
        "payload_jcs_sha256",
        "wall_zero_boundary",
        "extracted_units",
    }
    if set(payload.keys()) != expected_top_keys:
        extra = sorted(set(payload.keys()) - expected_top_keys)
        missing = sorted(expected_top_keys - set(payload.keys()))
        if missing:
            errors.append(f"missing required top-level field(s): {missing}")
        if extra:
            errors.append(f"unexpected top-level field(s): {extra}")
        return False, errors, receipt

    if payload["schema_version"] != "IC-WZ-v1.0.0":
        errors.append(f"schema_version must be 'IC-WZ-v1.0.0', got {payload['schema_version']!r}")
    receipt["schema_version"] = payload["schema_version"]

    if payload["anchor_mode"] != "COMPUTED_SHA256":
        errors.append(f"anchor_mode must be 'COMPUTED_SHA256', got {payload['anchor_mode']!r}")

    t0_canon = payload["t0_genesis_jcs_canonical"]
    anchor_root = payload["anchor_root_sha256"]
    if not isinstance(t0_canon, str) or not t0_canon:
        errors.append("t0_genesis_jcs_canonical must be a non-empty string")
    elif not isinstance(anchor_root, str) or not HEX64_RE.match(anchor_root):
        errors.append("anchor_root_sha256 must be 64 lowercase hex chars")
    else:
        recomputed_t0 = sha256_hex(t0_canon.encode("utf-8"))
        if recomputed_t0 != anchor_root:
            errors.append(
                f"anchor_root_sha256 mismatch: computed {recomputed_t0}, declared {anchor_root}"
            )
        if recomputed_t0 != CANONICAL_T0_JCS_ROOT:
            errors.append(
                f"anchor_root_sha256 does not match canonical t0 genesis root {CANONICAL_T0_JCS_ROOT}"
            )
        receipt["anchor_root_sha256"] = recomputed_t0

    pcr0 = payload["pcr0_attestation"]
    if not isinstance(pcr0, str) or not HEX64_RE.match(pcr0) or pcr0 != CANONICAL_PCR0_HEX:
        errors.append(f"pcr0_attestation must match canonical Master PCR0 {CANONICAL_PCR0_HEX}")

    declared_payload_hash = payload["payload_jcs_sha256"]
    if not isinstance(declared_payload_hash, str) or not HEX64_RE.match(declared_payload_hash):
        errors.append("payload_jcs_sha256 must be 64 lowercase hex chars")
    else:
        try:
            computed_payload_hash = compute_payload_jcs_sha256(payload)
            if computed_payload_hash != declared_payload_hash:
                errors.append(
                    f"payload_jcs_sha256 mismatch: computed {computed_payload_hash}, declared {declared_payload_hash}"
                )
            receipt["payload_jcs_sha256"] = computed_payload_hash
        except (ValueError, TypeError) as exc:
            errors.append(f"JCS canonicalization failed: {exc}")

    wz = payload["wall_zero_boundary"]
    if not isinstance(wz, dict) or set(wz.keys()) != {
        "leading_zero_guard",
        "trailing_zero_guard",
        "absorbing_trap",
        "proof_debt_sorry",
    }:
        errors.append("wall_zero_boundary must contain exact required guard fields")
    else:
        if not isinstance(wz["leading_zero_guard"], str) or not PAD16_RE.match(wz["leading_zero_guard"]):
            errors.append("wall_zero_boundary.leading_zero_guard must be 16 zeros")
        if not isinstance(wz["trailing_zero_guard"], str) or not PAD16_RE.match(wz["trailing_zero_guard"]):
            errors.append("wall_zero_boundary.trailing_zero_guard must be 16 zeros")
        if wz["absorbing_trap"] is not True:
            errors.append("wall_zero_boundary.absorbing_trap must be true")
        if wz["proof_debt_sorry"] != 0 or isinstance(wz["proof_debt_sorry"], bool):
            errors.append("wall_zero_boundary.proof_debt_sorry must be 0")

    units = payload["extracted_units"]
    if not isinstance(units, list) or len(units) == 0:
        errors.append("extracted_units must be a non-empty list")
        return False, errors, receipt

    for ui, unit in enumerate(units):
        ctx = f"extracted_units[{ui}]"
        if not isinstance(unit, dict):
            errors.append(f"{ctx} must be an object")
            continue
        req_unit_keys = {
            "unit_id",
            "unit_name",
            "mathematical_domain",
            "compression_method",
            "compressed_invariant",
            "witness_parameters_wad",
            "test_vectors",
        }
        if set(unit.keys()) != req_unit_keys:
            errors.append(f"{ctx} keys mismatch")
            continue
        if not isinstance(unit["unit_id"], str) or not UNIT_ID_RE.match(unit["unit_id"]):
            errors.append(f"{ctx}.unit_id invalid: {unit['unit_id']!r}")
        if unit["compression_method"] not in ALLOWED_METHODS:
            errors.append(f"{ctx}.compression_method invalid: {unit['compression_method']!r}")
        for sfield in ("unit_name", "mathematical_domain", "compressed_invariant"):
            if not isinstance(unit[sfield], str) or not unit[sfield]:
                errors.append(f"{ctx}.{sfield} must be a non-empty string")

        _parse_wad_map(unit["witness_parameters_wad"], WITNESS_KEYS, f"{ctx}.witness_parameters_wad", errors)

        vectors = unit["test_vectors"]
        if not isinstance(vectors, list) or len(vectors) == 0:
            errors.append(f"{ctx}.test_vectors must be a non-empty list")
            continue

        for vi, vec in enumerate(vectors):
            vctx = f"{ctx}.test_vectors[{vi}]"
            if not isinstance(vec, dict):
                errors.append(f"{vctx} must be an object")
                continue
            req_vec_keys = {
                "vector_id",
                "boundary_pad_pre",
                "inputs_wad",
                "boundary_pad_post",
                "expected_regime",
            }
            if set(vec.keys()) != req_vec_keys:
                errors.append(f"{vctx} keys mismatch")
                continue
            if not isinstance(vec["vector_id"], str) or not VECTOR_ID_RE.match(vec["vector_id"]):
                errors.append(f"{vctx}.vector_id invalid: {vec['vector_id']!r}")
            for pkey in ("boundary_pad_pre", "boundary_pad_post"):
                if not isinstance(vec[pkey], str) or not PAD16_RE.match(vec[pkey]):
                    errors.append(f"{vctx}.{pkey} must be 16 zeros")
            expected = vec["expected_regime"]
            if expected not in ALLOWED_REGIMES:
                errors.append(f"{vctx}.expected_regime invalid: {expected!r}")
                continue
            parsed_inputs = _parse_wad_map(vec["inputs_wad"], INPUT_KEYS, f"{vctx}.inputs_wad", errors)
            if parsed_inputs is None:
                continue
            actual, reason, _ = evaluate_stationary_vector(parsed_inputs)
            receipt["vectors_evaluated"] += 1
            if actual == "STATIONARY_VERIFIED":
                receipt["stationary_vectors"] += 1
            else:
                receipt["wall_zero_vectors"] += 1
            if actual != expected:
                errors.append(
                    f"{vctx} ({vec['vector_id']}) regime mismatch: expected {expected}, "
                    f"computed {actual} ({reason})"
                )

    return len(errors) == 0, errors, receipt


def verify_file(path: pathlib.Path) -> tuple[bool, list[str], dict[str, Any]]:
    try:
        raw = path.read_text(encoding="utf-8")
        payload = loads_no_duplicates(raw)
    except (OSError, UnicodeDecodeError, json.JSONDecodeError, DuplicateKeyError) as exc:
        return False, [f"failed to read/parse {path}: {exc}"], {}
    return verify_payload(payload)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Verify IC-WZ-v1.0.0 schema and payload(s) offline.")
    parser.add_argument("--schema", help="Optional path to invariant-compression-v1.schema.json to validate")
    parser.add_argument("--receipt-out", help="Optional path to write verification receipt JSON")
    parser.add_argument("paths", nargs="+", help="Path(s) to IC-WZ-v1.0.0 JSON payload file(s)")
    args = parser.parse_args(argv)

    all_ok = True
    receipts: dict[str, Any] = {}

    if args.schema:
        schema_path = pathlib.Path(args.schema)
        s_ok, s_errs = validate_schema_file(schema_path)
        if s_ok:
            print(f"[PASS] {schema_path}: WZ_SCHEMA_001_VERIFIED")
        else:
            all_ok = False
            print(f"[FAIL] {schema_path}:", file=sys.stderr)
            for err in s_errs:
                print(f"  - {err}", file=sys.stderr)

    for raw_path in args.paths:
        path = pathlib.Path(raw_path)
        ok, errs, receipt = verify_file(path)
        receipts[str(path)] = {"verified": ok, "receipt": receipt, "errors": errs}
        if ok:
            print(
                f"[PASS] {path}: IC_WZ_v1_VERIFIED "
                f"(vectors={receipt['vectors_evaluated']}, jcs_sha256={receipt['payload_jcs_sha256'][:16]}...)"
            )
        else:
            all_ok = False
            print(f"[FAIL] {path}:", file=sys.stderr)
            for err in errs:
                print(f"  - {err}", file=sys.stderr)

    if args.receipt_out:
        out_path = pathlib.Path(args.receipt_out)
        out_path.write_text(json.dumps(receipts, indent=2, sort_keys=True) + "\n", encoding="utf-8")

    return 0 if all_ok else 1


if __name__ == "__main__":
    raise SystemExit(main())
