#!/usr/bin/env bash
# Writes expected.yaml for each fixture from the output of deployer.
# Usage: update-fixtures.sh <deployer-checkout>
set -euo pipefail

checkout="${1:?usage: update-fixtures.sh <deployer-checkout>}"
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
pinned="$(tr -d '[:space:]' <"$here/fixtures/DEPLOYER_COMMIT")"
head="$(git -C "$checkout" rev-parse HEAD)"
if [ "$head" != "$pinned" ]; then
  echo "deployer is at $head, but DEPLOYER_COMMIT is $pinned" >&2
  exit 1
fi

for dir in "$here"/fixtures/*/; do
  (cd "$checkout" && go run . "${dir}values.yaml") >"${dir}expected.yaml"
done
