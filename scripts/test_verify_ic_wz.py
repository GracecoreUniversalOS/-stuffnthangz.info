#!/usr/bin/env python3
import copy
import json
import os
import pathlib
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.abspath(os.path.dirname(__file__)))
from verify_ic_wz import (
    INT256_MAX,
    MAX_DLS_MAG_WAD,
    MAX_XI_WAD,
    WAD,
    DuplicateKeyError,
    StationaryGuardStateMachine,
    compute_payload_jcs_sha256,
    div_trunc_zero,
    evaluate_stationary_vector,
    loads_no_duplicates,
    main as ic_wz_main,
    validate_schema_file,
    verify_file,
    verify_payload,
)

REPO_ROOT = pathlib.Path(__file__).resolve().parent.parent
SCHEMA_PATH = REPO_ROOT / "schemas" / "invariant-compression-v1.schema.json"
VALID_FIXTURE = REPO_ROOT / "fixtures" / "ic_wz_v1_valid.json"
ADV_BAD_ROOT = REPO_ROOT / "fixtures" / "ic_wz_v1_adversarial_bad_root.json"
ADV_OVERFLOW_XI = REPO_ROOT / "fixtures" / "ic_wz_v1_adversarial_overflow_xi.json"
ADV_FIXTURE_DEFAULT = REPO_ROOT / "fixtures" / "ic_wz_v1_adversarial_fixture_default.json"


class TestVerifyICWZ(unittest.TestCase):
    def test_wz_schema_001_repo_schema_valid_and_deduplicated(self) -> None:
        ok, errs = validate_schema_file(SCHEMA_PATH)
        self.assertTrue(ok, errs)

    def test_wz_schema_001_duplicate_key_rejected(self) -> None:
        dup_json = '{"wall_zero_boundary":{"trailing_zero_guard":"0","trailing_zero_guard":"0"}}'
        with self.assertRaises(DuplicateKeyError):
            loads_no_duplicates(dup_json)

        with tempfile.TemporaryDirectory() as tmp:
            bad_schema = pathlib.Path(tmp) / "dup.schema.json"
            bad_schema.write_text(dup_json, encoding="utf-8")
            ok, errs = validate_schema_file(bad_schema)
            self.assertFalse(ok)
            self.assertTrue(any("duplicate JSON key" in e for e in errs))

    def test_valid_fixture_passes_and_emits_receipt(self) -> None:
        ok, errs, receipt = verify_file(VALID_FIXTURE)
        self.assertTrue(ok, errs)
        self.assertEqual(receipt["vectors_evaluated"], 3)
        self.assertEqual(receipt["stationary_vectors"], 2)
        self.assertEqual(receipt["wall_zero_vectors"], 1)

        with tempfile.TemporaryDirectory() as tmp:
            receipt_path = pathlib.Path(tmp) / "receipt.json"
            rc = ic_wz_main(["--schema", str(SCHEMA_PATH), "--receipt-out", str(receipt_path), str(VALID_FIXTURE)])
            self.assertEqual(rc, 0)
            saved = json.loads(receipt_path.read_text(encoding="utf-8"))
            self.assertTrue(saved[str(VALID_FIXTURE)]["verified"])

    def test_adversarial_bad_genesis_root_rejected(self) -> None:
        ok, errs, _ = verify_file(ADV_BAD_ROOT)
        self.assertFalse(ok)
        self.assertTrue(any("anchor_root_sha256 mismatch" in e for e in errs))

    def test_adversarial_xi_overflow_claim_rejected(self) -> None:
        ok, errs, _ = verify_file(ADV_OVERFLOW_XI)
        self.assertFalse(ok)
        self.assertTrue(any("XI_OVERFLOW_BOUND_EXCEEDED" in e for e in errs))

    def test_adversarial_fixture_default_anchor_mode_rejected(self) -> None:
        ok, errs, _ = verify_file(ADV_FIXTURE_DEFAULT)
        self.assertFalse(ok)
        self.assertTrue(any("COMPUTED_SHA256" in e for e in errs))

    def test_tampered_payload_jcs_sha256_rejected(self) -> None:
        doc = loads_no_duplicates(VALID_FIXTURE.read_text(encoding="utf-8"))
        doc["extracted_units"][0]["unit_name"] = "Tampered Unit Name"
        ok, errs, _ = verify_payload(doc)
        self.assertFalse(ok)
        self.assertTrue(any("payload_jcs_sha256 mismatch" in e for e in errs))

    def test_arith_round_001_signed_truncation_toward_zero_and_headroom(self) -> None:
        # Negative small numerator truncates toward zero (0, NOT -1 like Python/Vyper //).
        self.assertEqual(div_trunc_zero(-1, WAD), 0)
        self.assertEqual(div_trunc_zero(-(WAD - 1), WAD), 0)
        self.assertEqual(div_trunc_zero(-WAD, WAD), -1)
        self.assertEqual(div_trunc_zero(-(WAD + 5), WAD), -1)
        self.assertEqual(div_trunc_zero(WAD + 5, WAD), 1)

        # Max boundary headroom: |xi| = 1e25 -> xi2 = 1e32 -> xi4 = 1e46 -> |dls*xi4| = 1e74 < int256.max
        xi2 = div_trunc_zero(MAX_XI_WAD * MAX_XI_WAD, WAD)
        xi4 = div_trunc_zero(xi2 * xi2, WAD)
        self.assertEqual(xi2, 10**32)
        self.assertEqual(xi4, 10**46)
        self.assertLess(MAX_DLS_MAG_WAD * xi4, INT256_MAX)

        regime, reason, diss = evaluate_stationary_vector(
            {
                "param_a": 0,
                "param_b": 0,
                "param_c": WAD,
                "param_dls": -MAX_DLS_MAG_WAD,
                "sigma_min": 1,
                "kappa_g": WAD,
                "xi_wad": -MAX_XI_WAD,
            }
        )
        self.assertEqual(regime, "STATIONARY_VERIFIED")
        self.assertEqual(reason, "OK")
        self.assertEqual(diss, -(10**56))

    def test_wz_init_001_unlatched_genesis_and_absorbing_wall_zero(self) -> None:
        sm = StationaryGuardStateMachine()
        self.assertFalse(sm.wall_zero_trapped)
        self.assertFalse(sm.promotion_allowed)

        valid_vec = {
            "param_a": 0,
            "param_b": 0,
            "param_c": WAD,
            "param_dls": -5 * 10**17,
            "sigma_min": 10**17,
            "kappa_g": WAD,
            "xi_wad": WAD,
        }
        regime, _, _ = sm.step(valid_vec)
        self.assertEqual(regime, "STATIONARY_VERIFIED")
        self.assertFalse(sm.wall_zero_trapped)

        # Trip WallZero with a forcing breach
        bad_vec = copy.deepcopy(valid_vec)
        bad_vec["param_a"] = 1
        regime, reason, _ = sm.step(bad_vec)
        self.assertEqual(regime, "WALL_ZERO_TRAP")
        self.assertEqual(reason, "BIFURCATION_CONSTRAINT_VIOLATION")
        self.assertTrue(sm.wall_zero_trapped)

        # Subsequent valid input remains absorbed in WallZero
        regime, reason, _ = sm.step(valid_vec)
        self.assertEqual(regime, "WALL_ZERO_TRAP")
        self.assertEqual(reason, "WALL_ZERO_ABSORBING")
        self.assertTrue(sm.wall_zero_trapped)
        self.assertFalse(sm.promotion_allowed)

    def test_compute_payload_jcs_sha256_deterministic(self) -> None:
        doc = loads_no_duplicates(VALID_FIXTURE.read_text(encoding="utf-8"))
        self.assertEqual(compute_payload_jcs_sha256(doc), doc["payload_jcs_sha256"])


if __name__ == "__main__":
    unittest.main()
