#!/usr/bin/env bash
# Runs one series of the bench workflow: one cold run, then two warm runs,
# one after another, and prints "<mode> <run id>" for each.
#
#   scripts/run-series.sh [series-name]
#
# Needs the GitHub CLI (gh), signed in with permission to run workflows.
set -euo pipefail
series=${1:-$(date -u +%Y%m%dT%H%M)}
repo=${REPO:-$(gh repo view --json nameWithOwner -q .nameWithOwner)}
latest() {
  gh run list -R "$repo" -w bench.yml -e workflow_dispatch -L 1 --json databaseId -q '.[0].databaseId // 0'
}
for mode in cold warm warm; do
  before=$(latest)
  gh workflow run bench.yml -R "$repo" -f cache_mode="$mode" -f series="$series" >/dev/null
  id=$before
  for _ in $(seq 60); do
    id=$(latest)
    [ "$id" != "$before" ] && break
    sleep 5
  done
  if [ "$id" = "$before" ]; then
    echo "the $mode run did not start" >&2
    exit 1
  fi
  gh run watch -R "$repo" "$id" --exit-status >/dev/null 2>&1 || echo "run $id did not succeed" >&2
  echo "$mode $id"
done
