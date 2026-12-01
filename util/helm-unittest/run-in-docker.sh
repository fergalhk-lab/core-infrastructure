#!/usr/bin/env bash
# Runs the chart tests in a container with the pinned tools.
# Usage: run-in-docker.sh [<root>]
# The default root is the git top level of the current directory.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="${1:-$(git rev-parse --show-toplevel)}"
root="$(cd "$root" && pwd)"
image=helm-unittest:local

docker build --quiet --tag "$image" "$here" >/dev/null
exec docker run --rm \
  --user "$(id -u):$(id -g)" \
  --env HOME=/tmp \
  --volume "$here:/opt/helm-unittest/src:ro" \
  --volume "$root:/work:ro" \
  "$image" /opt/helm-unittest/src/run.sh /work
