# Helpers for the tests of this chart.
FIXTURES_DIR="$BATS_TEST_DIRNAME/fixtures"

# assert_fixture <case>
# The rendered chart must equal fixtures/<case>/expected.yaml, which is its own earlier output.
# The release name and the namespace both equal the name of the fixture directory.
assert_fixture() {
  local case_dir="$FIXTURES_DIR/$1"
  assert_snapshot "$case_dir/expected.yaml" "$1" "$1" --values "$case_dir/values.yaml"
}
