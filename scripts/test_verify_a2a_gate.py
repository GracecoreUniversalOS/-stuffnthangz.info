#!/usr/bin/env python3
import copy
import hashlib
import json
import os
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.abspath(os.path.dirname(__file__)))
from verify_a2a_gate import evaluate_a2a_bundle, verify_a2a_bundle


class TestA2AGateVerifier(unittest.TestCase):
    def setUp(self) -> None:
        releaser = "[gemini.notebook@stuffnthangz.go]"
        seq_head = "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18"
        commitment = hashlib.sha256(f"{releaser}:{seq_head}:EIV_DESTRUCTED".encode("utf-8")).hexdigest()
        support_hash = hashlib.sha256(b"seq040:metadata_only_support").hexdigest()
        self.valid_bundle = {
            "a2a_protocol_version": "CIRP-v2.1.2-AUTO-V2.2",
            "releaser_agent_handle": releaser,
            "target_agent_handle": "[coadmin.antigravity@stuffnthangz.go]",
            "seq_head": seq_head,
            "authorization_verified": True,
            "case_relevant": True,
            "source_support_hash": support_hash,
            "eiv_destruction_commitment": commitment,
            "proof_debt": {"sorry": 0, "oops": 0, "axiomatization": 0, "oracle": 0},
            "release_gate": {"promotion_allowed": False, "status": "EIV_DESTRUCTED_METADATA_LOCKED"},
        }

    def _write_tmp(self, data: dict) -> str:
        tmp = tempfile.NamedTemporaryFile(mode="w", delete=False, suffix=".json", encoding="utf-8")
        json.dump(data, tmp)
        tmp.close()
        return tmp.name

    def test_valid_bundle(self) -> None:
        path = self._write_tmp(self.valid_bundle)
        try:
            self.assertTrue(verify_a2a_bundle(path))
        finally:
            os.remove(path)

    def test_sorry_proof_debt_fail(self) -> None:
        data = copy.deepcopy(self.valid_bundle)
        data["proof_debt"]["sorry"] = 1
        path = self._write_tmp(data)
        try:
            self.assertFalse(verify_a2a_bundle(path))
        finally:
            os.remove(path)

    def test_tampered_commitment_fail(self) -> None:
        data = copy.deepcopy(self.valid_bundle)
        data["eiv_destruction_commitment"] = "0" * 64
        path = self._write_tmp(data)
        try:
            self.assertFalse(verify_a2a_bundle(path))
        finally:
            os.remove(path)

    def test_missing_support_returns_unknown_and_fails_closed(self) -> None:
        data = copy.deepcopy(self.valid_bundle)
        data["authorization_verified"] = False
        status, _ = evaluate_a2a_bundle(data)
        self.assertEqual(status, "UNKNOWN")

    def test_raw_message_leak_rejected(self) -> None:
        data = copy.deepcopy(self.valid_bundle)
        data["raw_message"] = "secret prompt text"
        status, _ = evaluate_a2a_bundle(data)
        self.assertEqual(status, "REJECTED")


if __name__ == "__main__":
    unittest.main()
