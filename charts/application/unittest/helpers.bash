# Helpers for the tests of this chart.
FIXTURES_DIR="$BATS_TEST_DIRNAME/fixtures"

# assert_compat <case>
# The rendered chart must equal the frozen output of deployer, after normalisation.
assert_compat() {
  local case_dir="$FIXTURES_DIR/$1" name
  name="$(yq '.name' "$case_dir/values.yaml")"
  # Render to a file first. A failed render then fails the test; a pipe would hide it.
  render "$name" "$name" --values "$case_dir/values.yaml" >"$BATS_TEST_TMPDIR/rendered.yaml"
  normalise <"$BATS_TEST_TMPDIR/rendered.yaml" >"$BATS_TEST_TMPDIR/actual.json"
  normalise --filter "$BATS_TEST_DIRNAME/deployer-differences.jq" <"$case_dir/expected.yaml" >"$BATS_TEST_TMPDIR/expected.json"
  assert_same_objects "$BATS_TEST_TMPDIR/expected.json" "$BATS_TEST_TMPDIR/actual.json"
}
