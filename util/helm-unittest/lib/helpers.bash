# Helpers for BATS tests of Helm charts.
# A test file starts with: load "$HELM_UNITTEST_LIB/helpers"
# run.sh exports CHART_DIR and HELM_UNITTEST_LIB.

# render <release> <namespace> [helm args...]
render() {
  local release="$1" namespace="$2"
  shift 2
  helm template "$release" "$CHART_DIR" --namespace "$namespace" "$@"
}

# normalise: standard input to standard output.
normalise() {
  "$HELM_UNITTEST_LIB/normalise.sh"
}

# assert_same_objects <expected.json> <actual.json>
assert_same_objects() {
  diff -u "$1" "$2"
}

# assert_render_fails <text> <render args...>
# The render must fail and its output must contain the text.
assert_render_fails() {
  local text="$1" output
  shift
  if output="$(render "$@" 2>&1)"; then
    echo "render succeeded, but it should fail" >&2
    echo "$output" >&2
    return 1
  fi
  if [[ "$output" != *"$text"* ]]; then
    echo "render failed, but the output does not contain: $text" >&2
    echo "$output" >&2
    return 1
  fi
}

# assert_schema_rejects <render args...>
# The render must fail and its output must name the schema.
assert_schema_rejects() {
  local output
  if output="$(render "$@" 2>&1)"; then
    echo "render succeeded, but the schema should reject the input" >&2
    echo "$output" >&2
    return 1
  fi
  if [[ "${output,,}" != *schema* ]]; then
    echo "render failed, but the output does not name the schema" >&2
    echo "$output" >&2
    return 1
  fi
}

# assert_snapshot <snapshot-file> <release> <namespace> [helm args...]
# The rendered text must equal the snapshot file.
# When HELM_UNITTEST_UPDATE is 1, the render replaces the snapshot file.
assert_snapshot() {
  local snapshot="$1" rendered="$BATS_TEST_TMPDIR/snapshot-rendered.yaml"
  shift
  # Render to a file first. A failed render then fails the test; a pipe would hide it.
  render "$@" >"$rendered"
  if [ "${HELM_UNITTEST_UPDATE:-}" = 1 ]; then
    cp "$rendered" "$snapshot"
    return 0
  fi
  if [ ! -f "$snapshot" ]; then
    echo "snapshot file is missing: $snapshot" >&2
    echo "create it with: run.sh --update-snapshots or run-in-docker.sh --update-snapshots" >&2
    return 1
  fi
  diff -u "$snapshot" "$rendered"
}
