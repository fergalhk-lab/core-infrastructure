#!/usr/bin/env bash
# Reads a multi-document YAML stream on standard input.
# Writes one JSON array, sorted by kind, namespace, name and apiVersion.
# Usage: normalise.sh [--filter <file.jq>]
set -euo pipefail

filter=""
if [ $# -eq 2 ] && [ "$1" = "--filter" ]; then
  filter="$2"
elif [ $# -ne 0 ]; then
  echo "usage: normalise.sh [--filter <file.jq>]" >&2
  exit 2
fi

# Remove null and empty-object values of objects at any depth.
# Empty strings and empty arrays stay.
clean='
  def clean:
    if type == "object" then
      with_entries(.value |= clean | select(.value != null and .value != {}))
    elif type == "array" then map(clean)
    else . end;
  clean | sort_by([.kind, (.metadata.namespace // ""), .metadata.name, .apiVersion])
'

# Steps: all documents to one array, drop null documents, chart filter, clean, sort.
yq -o=json -I=0 '.' \
  | jq -s 'map(select(. != null))' \
  | if [ -n "$filter" ]; then jq -f "$filter"; else cat; fi \
  | jq -S "$clean"
