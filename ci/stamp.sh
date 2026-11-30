#!/usr/bin/env bash
# Appends "<phase> <unix-ms>" to the job's stamps file ($BENCH_STAMPS). Each
# phase's duration is the gap to the previous stamp; tools/report sums them up.
set -euo pipefail
phase=${1:?usage: stamp.sh PHASE}
t=$(date +%s%3N 2>/dev/null || true)
case "$t" in
  "" | *N) # BSD date (macOS) has no %N
    t=$(perl -MTime::HiRes=time -e 'printf("%d", time()*1000)' 2>/dev/null ||
      python3 -c 'import time; print(int(time.time() * 1000))') ;;
esac
echo "$phase $t" >> "${BENCH_STAMPS:?BENCH_STAMPS is not set}"
