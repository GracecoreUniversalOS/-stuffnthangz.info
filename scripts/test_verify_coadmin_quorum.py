#!/usr/bin/env python3
import copy
import json
import pathlib
import sys
import unittest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import verify_coadmin_quorum as v

REPO_ROOT = pathlib.Path(__file__).resolve().parent.parent
FIXTURE_PATH = REPO_ROOT / "fixtures" / "coadmin_quorum_jason_seq041.json"


class TestVerifyCoAdminQuorum(unittest.TestCase):
    def setUp(self):
        self.bundle = v.load_strict_json(FIXTURE_PATH.read_text(encoding="utf-8"))

    def test_valid_fixture_passes(self):
        errors = v.verify_coadmin_quorum_bundle(self.bundle)
        self.assertEqual(errors, [])
        self.assertEqual(
            self.bundle["quorum_commitment_sha256"],
            "2fc1e912beadbf879f050fa8859fe168e10b37713beb7961914f657d1b50aaa6",
        )
        self.assertEqual(self.bundle["canonical_bytes_len"], 908)

    def test_cli_passes_on_repo_fixture(self):
        self.assertEqual(v.main(["verify_coadmin_quorum.py", str(FIXTURE_PATH)]), 0)

    def test_duplicate_json_key_rejected(self):
        raw = '{"a": 1, "a": 2}'
        with self.assertRaises(ValueError):
            v.load_strict_json(raw)

    def test_tampered_commitment_rejected(self):
        bad = copy.deepcopy(self.bundle)
        bad["quorum_commitment_sha256"] = "0" * 64
        errors = v.verify_coadmin_quorum_bundle(bad)
        self.assertTrue(any("quorum_commitment_sha256 mismatch" in e for e in errors))

    def test_self_quorum_duplicate_email_rejected(self):
        bad = copy.deepcopy(self.bundle)
        bad["quorum"]["co_admin_2"]["email"] = bad["quorum"]["co_admin_1"]["email"]
        commit, length = v.compute_quorum_commitment(bad["quorum"])
        bad["quorum_commitment_sha256"] = commit
        bad["canonical_bytes_len"] = length
        errors = v.verify_coadmin_quorum_bundle(bad)
        self.assertTrue(any("distinct physical principals" in e for e in errors))

    def test_nonzero_proof_debt_rejected(self):
        bad = copy.deepcopy(self.bundle)
        bad["quorum"]["proof_debt"]["sorry"] = 1
        commit, length = v.compute_quorum_commitment(bad["quorum"])
        bad["quorum_commitment_sha256"] = commit
        bad["canonical_bytes_len"] = length
        errors = v.verify_coadmin_quorum_bundle(bad)
        self.assertTrue(any("proof_debt" in e for e in errors))

    def test_unauthorized_promotion_allowed_rejected(self):
        bad = copy.deepcopy(self.bundle)
        bad["quorum"]["promotion_allowed"] = True
        commit, length = v.compute_quorum_commitment(bad["quorum"])
        bad["quorum_commitment_sha256"] = commit
        bad["canonical_bytes_len"] = length
        errors = v.verify_coadmin_quorum_bundle(bad)
        self.assertTrue(any("promotion_allowed" in e for e in errors))


if __name__ == "__main__":
    unittest.main()
