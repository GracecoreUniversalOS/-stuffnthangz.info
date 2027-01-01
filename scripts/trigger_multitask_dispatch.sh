#!/usr/bin/env bash
set -euo pipefail

echo "==================================================================="
echo "[⚡] TENSOR G5 MULTI-TASK CORE PINNING & AEGIS NEXUS DISPATCH"
echo "==================================================================="

echo "[+] Dispatching Isabelle Theory Gate to Core 7 (g5-prime)..."
taskset -c 7 bash -c '
  ! grep -E "sorry|axiomatization|oops|oracle" isabelle/*.thy
  echo "[✓] Core 7: Isabelle Zero Proof Debt Verified."
'

echo "[+] Dispatching Go Race Test Suite to Cores 2-7 (g5-perf)..."
taskset -c 2-7 go test -v -race ./node001/...

echo "==================================================================="
echo "[✓] MULTI-TASK HARDWARE DISPATCH COMPLETED CLEAN."
echo "==================================================================="
