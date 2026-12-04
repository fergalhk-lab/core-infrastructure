#!/usr/bin/env bash
# Lists the server image directories to build.
#
# Inputs (environment):
#   GITHUB_EVENT_NAME  pull_request, push or workflow_dispatch
#   GITHUB_BASE_REF    base branch name (pull_request)
#   BEFORE_SHA         commit before the push (push)
#   GITHUB_SHA         commit after the push (push)
#   GITHUB_OUTPUT      file to append the outputs to
#
# Outputs (appended to GITHUB_OUTPUT):
#   matrix=<compact JSON list of image directories>
#   has_changes=true|false
#
# Run from the repository root.
set -euo pipefail

all_dirs() {
  find compute/images/server -mindepth 2 -maxdepth 2 -name '*.pkr.hcl' -printf '%h\n'
}

changed_dirs() {
  local dir
  git -c core.quotePath=false diff --no-renames --name-only "$1" |
    { grep -E '^compute/images/server/[^/]+/' || true; } |
    cut -d/ -f1-4 |
    sort -u |
    while read -r dir; do
      if [ -d "$dir" ]; then
        echo "$dir"
      fi
    done
}

case "${GITHUB_EVENT_NAME}" in
  pull_request)
    dirs=$(changed_dirs "origin/${GITHUB_BASE_REF}...HEAD")
    ;;
  push)
    if git cat-file -e "${BEFORE_SHA:-}^{commit}" 2>/dev/null; then
      dirs=$(changed_dirs "${BEFORE_SHA}..${GITHUB_SHA}")
    else
      dirs=$(all_dirs)
    fi
    ;;
  workflow_dispatch)
    dirs=$(all_dirs)
    ;;
  *)
    echo "unsupported event: ${GITHUB_EVENT_NAME}" >&2
    exit 1
    ;;
esac

matrix=$(printf '%s\n' "$dirs" | { grep . || true; } | sort -u | jq -R . | jq -sc .)

echo "matrix=${matrix}" >> "$GITHUB_OUTPUT"
if [ "$matrix" = "[]" ]; then
  echo "has_changes=false" >> "$GITHUB_OUTPUT"
else
  echo "has_changes=true" >> "$GITHUB_OUTPUT"
fi
