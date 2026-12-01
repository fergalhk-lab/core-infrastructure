# Helpers for the tests of this chart.
FIXTURES_DIR="$BATS_TEST_DIRNAME/fixtures"

# assert_compat <case>
# The rendered chart must equal the frozen output of deployer, after normalisation.
assert_compat() {
  local case_dir="$FIXTURES_DIR/$1" name
  name="$(yq '.name' "$case_dir/values.yaml")"
  render "$name" "$name" --values "$case_dir/values.yaml" | normalise >"$BATS_TEST_TMPDIR/actual.json"
  normalise --filter "$BATS_TEST_DIRNAME/deployer-differences.jq" <"$case_dir/expected.yaml" >"$BATS_TEST_TMPDIR/expected.json"
  assert_same_objects "$BATS_TEST_TMPDIR/expected.json" "$BATS_TEST_TMPDIR/actual.json"
}
