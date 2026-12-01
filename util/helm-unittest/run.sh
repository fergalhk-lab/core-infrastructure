#!/usr/bin/env bash
# Runs the BATS tests of every chart below <root> that has a unittest directory.
# Usage: run.sh [--install-only] [--no-install] [--update-snapshots] [<root>]
# --update-snapshots makes assert_snapshot write the snapshot files.
# The root must then be writable.
set -euo pipefail

HELM_VERSION=4.1.3
YQ_VERSION=4.49.2
BATS_VERSION=1.11.1
JQ_VERSION=1.7.1

# SHA-256 values. Helm: the .sha256sum file of the release on get.helm.sh.
# yq: the SHA-256 column of the "checksums" file of the release.
# jq: sha256sum.txt of the release. bats-core: computed from the source archive.
HELM_SHA256_amd64=02ce9722d541238f81459938b84cf47df2fdf1187493b4bfb2346754d82a4700
HELM_SHA256_arm64=5db45e027cc8de4677ec869e5d803fc7631b0bab1c1eb62ac603a62d22359a43
YQ_SHA256_amd64=be2c0ddcf426b6a231648610ec5d1666ae50e9f6473e82f6486f9f4cb6e3e2f7
YQ_SHA256_arm64=783aa3c3beedcf2bf4aaf6262eca38b92a16d3ea31e2218ca80ba8ec7226b248
JQ_SHA256_amd64=5942c9b0934e510ee61eb3e30273f1b3fe2590df93933a93d7c58b81d19c8ff5
JQ_SHA256_arm64=4dd2d8a0661df0b22f1bb9a1f9830f06b6f3b8f7d91211a1ef5d7c4f06a8b4a5
BATS_SHA256=5c57ed9616b78f7fd8c553b9bae3c7c9870119edd727ec17dbd1185c599f79d9

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOLS="${HELM_UNITTEST_TOOLS:-$HOME/.cache/helm-unittest}"

install_only=false
no_install=false
update_snapshots=false
root=.
root_set=false
while [ $# -gt 0 ]; do
  case "$1" in
    --install-only) install_only=true ;;
    --no-install) no_install=true ;;
    --update-snapshots) update_snapshots=true ;;
    -*) echo "unknown option: $1" >&2; exit 2 ;;
    *)
      if [ "$root_set" = true ]; then
        echo "usage: run.sh [--install-only] [--no-install] [--update-snapshots] [<root>]" >&2
        exit 2
      fi
      root="$1"
      root_set=true
      ;;
  esac
  shift
done

download_dir=""
cleanup() { if [ -n "$download_dir" ]; then rm -rf "$download_dir"; fi; }
trap cleanup EXIT

# fetch <url> <sha256> <file>: downloads a file and checks its checksum.
fetch() {
  if [ -z "$download_dir" ]; then
    mkdir -p "$TOOLS"
    download_dir="$(mktemp -d "$TOOLS/download.XXXXXX")"
  fi
  curl -fsSL --retry 3 -o "$download_dir/$3" "$1"
  local actual
  actual="$(sha256sum "$download_dir/$3" | cut -d' ' -f1)"
  if [ "$actual" != "$2" ]; then
    echo "checksum mismatch for $1: expected $2, got $actual" >&2
    exit 1
  fi
}

# present <tool> <version>: true when the tool is installed at that version.
present() { [ -f "$TOOLS/.installed-$1-$2" ] && [ -x "$TOOLS/bin/$1" ]; }
mark() { touch "$TOOLS/.installed-$1-$2"; }

install_tools() {
  local os arch
  os="$(uname -s)"
  case "$(uname -m)" in
    x86_64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) arch="" ;;
  esac
  if [ "$os" != Linux ] || [ -z "$arch" ]; then
    echo "unsupported platform $os/$(uname -m): the installer supports linux amd64 and arm64. Install the tools yourself and use --no-install." >&2
    exit 1
  fi
  local sum

  if ! present helm "$HELM_VERSION"; then
    sum="HELM_SHA256_$arch"
    fetch "https://get.helm.sh/helm-v$HELM_VERSION-linux-$arch.tar.gz" "${!sum}" helm.tgz
    mkdir -p "$TOOLS/bin"
    tar -xzf "$download_dir/helm.tgz" -C "$download_dir"
    install -m 0755 "$download_dir/linux-$arch/helm" "$TOOLS/bin/helm"
    mark helm "$HELM_VERSION"
  fi

  if ! present yq "$YQ_VERSION"; then
    sum="YQ_SHA256_$arch"
    fetch "https://github.com/mikefarah/yq/releases/download/v$YQ_VERSION/yq_linux_$arch" "${!sum}" yq
    mkdir -p "$TOOLS/bin"
    install -m 0755 "$download_dir/yq" "$TOOLS/bin/yq"
    mark yq "$YQ_VERSION"
  fi

  if ! present jq "$JQ_VERSION"; then
    sum="JQ_SHA256_$arch"
    fetch "https://github.com/jqlang/jq/releases/download/jq-$JQ_VERSION/jq-linux-$arch" "${!sum}" jq
    mkdir -p "$TOOLS/bin"
    install -m 0755 "$download_dir/jq" "$TOOLS/bin/jq"
    mark jq "$JQ_VERSION"
  fi

  if ! present bats "$BATS_VERSION"; then
    fetch "https://github.com/bats-core/bats-core/archive/refs/tags/v$BATS_VERSION.tar.gz" "$BATS_SHA256" bats.tgz
    tar -xzf "$download_dir/bats.tgz" -C "$download_dir"
    "$download_dir/bats-core-$BATS_VERSION/install.sh" "$TOOLS" >/dev/null
    mark bats "$BATS_VERSION"
  fi
}

if ! $no_install; then
  install_tools
fi
export PATH="$TOOLS/bin:$PATH"

if $install_only; then
  exit 0
fi

root="$(cd "$root" && pwd)"
charts=()
while IFS= read -r chart_file; do
  chart_dir="$(dirname "$chart_file")"
  if [ -n "$(find "$root/$chart_dir/unittest" -maxdepth 1 -name '*.bats' -print -quit 2>/dev/null)" ]; then
    charts+=("$chart_dir")
  fi
done < <(cd "$root" && find . \( -name .git -o -name .worktrees \) -prune -o -name Chart.yaml -print | sort | sed 's|^\./||')

if [ "${#charts[@]}" -eq 0 ]; then
  echo "no chart with a unittest directory found below $root" >&2
  exit 1
fi

if $update_snapshots; then
  export HELM_UNITTEST_UPDATE=1
fi

failed=0
for chart in "${charts[@]}"; do
  echo "== $chart"
  if ! CHART_DIR="$root/$chart" HELM_UNITTEST_LIB="$SCRIPT_DIR/lib" bats "$root/$chart/unittest"; then
    failed=1
  fi
done
exit "$failed"
