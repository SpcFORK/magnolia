#!/usr/bin/env bash
# Run each listed backend/case pair exactly once across the requested shards.
set -euo pipefail
if [ "$#" != 3 ] || [[ ! "$2" =~ ^[0-9]+$ ]] || [[ ! "$3" =~ ^[1-9][0-9]*$ ]] || (( 10#$2 >= 10#$3 )); then
  echo 'usage: run-ci-shard.sh MAGNOLIA SHARD SHARD_COUNT' >&2
  exit 2
fi
root=$(cd "$(dirname "$0")/../.." && pwd)
mg=$1
shard=$((10#$2))
count=$((10#$3))
index=0
while IFS=$'\t' read -r backends case_name; do
  [[ -z "$backends" || "$backends" == \#* ]] && continue
  if (( index % count == shard )); then
    echo "Conformance shard $shard: $case_name ($backends)"
    if ! "$root/test/conformance/run.sh" -m "$mg" -b "$backends" "$case_name"; then
      echo "::error::Conformance shard $shard failed: $case_name ($backends)" >&2
      exit 1
    fi
  fi
  index=$((index + 1))
done < "$root/test/conformance/ci-cases.tsv"
