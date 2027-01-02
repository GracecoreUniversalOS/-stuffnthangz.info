#!/usr/bin/env python3
import os
import pathlib
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.abspath(os.path.dirname(__file__)))
from verify_cross_language_gates import (
    CANONICAL_T0_HI,
    CANONICAL_T0_JCS_ROOT,
    CANONICAL_T0_LO,
    WAD,
    check_arithmetic_boundary_parity,
    check_noir_circuit,
    check_solidity_contract,
    check_vyper_contract,
    run_all_checks,
    solidity_div,
    vyper_div_trunc_zero,
)

REPO_ROOT = pathlib.Path(__file__).resolve().parent.parent


class TestCrossLanguageGates(unittest.TestCase):
    def test_repo_cross_language_gates_pass(self) -> None:
        ok, errs, receipt = run_all_checks(REPO_ROOT)
        self.assertTrue(ok, errs)
        self.assertTrue(all(receipt["gates"].values()))

    def test_arith_round_001_sol_vyper_parity_vs_raw_floor_div(self) -> None:
        # Raw floor division (-1 // WAD == -1) differs from truncate-toward-zero (0).
        self.assertEqual((-1) // WAD, -1)
        self.assertEqual(solidity_div(-1, WAD), 0)
        self.assertEqual(vyper_div_trunc_zero(-1, WAD), 0)
        self.assertEqual(check_arithmetic_boundary_parity(), [])

    def test_wz_init_001_rejects_initially_trapped_solidity_and_vyper(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            bad_sol = pathlib.Path(tmp) / "Bad.sol"
            bad_sol.write_text("bool public wallZeroTrapped = true;", encoding="utf-8")
            self.assertTrue(any("WZ-INIT-001" in e for e in check_solidity_contract(bad_sol)))

            bad_vy = pathlib.Path(tmp) / "Bad.vy"
            bad_vy.write_text("@deploy\ndef __init__():\n    self.wall_zero_trapped = True\n", encoding="utf-8")
            self.assertTrue(any("WZ-INIT-001" in e for e in check_vyper_contract(bad_vy)))

    def test_noir_commit_001_rejects_nonzero_only_placeholder(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            bad_nr = pathlib.Path(tmp) / "main.nr"
            bad_nr.write_text("fn main(public_t0_root: pub Field) { assert(public_t0_root != 0); }", encoding="utf-8")
            errs = check_noir_circuit(bad_nr)
            self.assertTrue(any("NOIR-COMMIT-001" in e for e in errs))

    def test_bn254_limb_decomposition_exact(self) -> None:
        self.assertEqual(((CANONICAL_T0_HI << 128) | CANONICAL_T0_LO), int(CANONICAL_T0_JCS_ROOT, 16))
        self.assertLess(CANONICAL_T0_HI, 1 << 128)
        self.assertLess(CANONICAL_T0_LO, 1 << 128)


if __name__ == "__main__":
    unittest.main()
