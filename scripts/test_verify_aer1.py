import copy
import hashlib
import json
import pathlib
import tempfile
import unittest

from verify_aer1 import (
    CONTENT_TRUST_BOUNDARY,
    compute_merkle_root,
    sha256_hex,
    verify_bundle,
    main as aer1_main,
)


def make_valid_bundle() -> dict:
    steps = [
        ('{"action":"init","seq":0}', "rcpt-000"),
        ('{"action":"verify_t0","seq":1}', "rcpt-001"),
        ('{"action":"seal_close","seq":2}', "rcpt-002"),
    ]
    receipts = []
    leaves = []
    for seq, (canonical, rid) in enumerate(steps):
        out_hash = sha256_hex(canonical.encode("utf-8"))
        receipts.append(
            {
                "seq": seq,
                "receipt_id": rid,
                "canonical_bytes": canonical,
                "output_hash": out_hash,
            }
        )
        leaves.append(hashlib.sha256(f"{seq}:{out_hash}".encode("utf-8")).digest())

    return {
        "merkle_version": "seq-output-v1",
        "content_trust_boundary": CONTENT_TRUST_BOUNDARY,
        "provenance_class": "EXECUTED BY ZAMBO",
        "receipts": receipts,
        "workflow_close": {
            "receipt_count": len(receipts),
            "final_output_hash": receipts[-1]["output_hash"],
            "merkle_root": compute_merkle_root(leaves),
        },
    }


class VerifyAER1Tests(unittest.TestCase):
    def test_valid_seq_output_v1_bundle_passes(self) -> None:
        ok, errs = verify_bundle(make_valid_bundle())
        self.assertTrue(ok, errs)

    def test_tampered_canonical_bytes_fails(self) -> None:
        bundle = make_valid_bundle()
        bundle["receipts"][1]["canonical_bytes"] = '{"action":"tampered","seq":1}'
        ok, errs = verify_bundle(bundle)
        self.assertFalse(ok)
        self.assertTrue(any("output_hash mismatch" in e for e in errs))

    def test_reordered_receipts_fails(self) -> None:
        bundle = make_valid_bundle()
        bundle["receipts"][0], bundle["receipts"][1] = bundle["receipts"][1], bundle["receipts"][0]
        ok, errs = verify_bundle(bundle)
        self.assertFalse(ok)
        self.assertTrue(any("out of order" in e for e in errs))

    def test_dropped_receipt_fails(self) -> None:
        bundle = make_valid_bundle()
        bundle["receipts"].pop(1)
        ok, errs = verify_bundle(bundle)
        self.assertFalse(ok)
        self.assertTrue(any("non-contiguous" in e or "receipt_count" in e for e in errs))

    def test_missing_trust_boundary_or_provenance_fails(self) -> None:
        bundle = make_valid_bundle()
        bundle["content_trust_boundary"] = "untrusted"
        bundle["provenance_class"] = "UNKNOWN"
        ok, errs = verify_bundle(bundle)
        self.assertFalse(ok)
        self.assertGreaterEqual(len(errs), 2)

    def test_tampered_merkle_root_fails(self) -> None:
        bundle = make_valid_bundle()
        bundle["workflow_close"]["merkle_root"] = "0" * 64
        ok, errs = verify_bundle(bundle)
        self.assertFalse(ok)
        self.assertTrue(any("merkle_root mismatch" in e for e in errs))

    def test_cli_exit_codes(self) -> None:
        bundle = make_valid_bundle()
        with tempfile.TemporaryDirectory() as tmp:
            valid_path = pathlib.Path(tmp) / "valid.json"
            valid_path.write_text(json.dumps(bundle), encoding="utf-8")
            self.assertEqual(aer1_main([str(valid_path)]), 0)

            bad_bundle = copy.deepcopy(bundle)
            bad_bundle["workflow_close"]["merkle_root"] = "f" * 64
            bad_path = pathlib.Path(tmp) / "bad.json"
            bad_path.write_text(json.dumps(bad_bundle), encoding="utf-8")
            self.assertEqual(aer1_main([str(bad_path)]), 1)


if __name__ == "__main__":
    unittest.main()
