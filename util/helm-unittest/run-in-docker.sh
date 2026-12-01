#!/usr/bin/env bash
# Runs the chart tests in a container with the pinned tools.
# Usage: run-in-docker.sh [--update-snapshots] [<root>]
# The default root is the git top level of the current directory.
# Only --update-snapshots mounts the root read-write.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
update=false
root=""
while [ $# -gt 0 ]; do
  case "$1" in
    --update-snapshots) update=true ;;
    -*) echo "unknown option: $1" >&2; exit 2 ;;
    *)
      if [ -n "$root" ]; then
        echo "usage: run-in-docker.sh [--update-snapshots] [<root>]" >&2
        exit 2
      fi
      root="$1"
      ;;
  esac
  shift
done
root="${root:-$(git rev-parse --show-toplevel)}"
root="$(cd "$root" && pwd)"
image=helm-unittest:local

mount="ro"
args=()
if $update; then
  mount="rw"
  args=(--update-snapshots)
fi

docker build --quiet --tag "$image" "$here" >/dev/null
exec docker run --rm \
  --user "$(id -u):$(id -g)" \
  --env HOME=/tmp \
  --volume "$here:/opt/helm-unittest/src:ro" \
  --volume "$root:/work:$mount" \
  "$image" /opt/helm-unittest/src/run.sh ${args[@]+"${args[@]}"} /work
