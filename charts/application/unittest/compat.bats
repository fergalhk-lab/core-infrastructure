load "$HELM_UNITTEST_LIB/helpers"
load helpers

@test "compat: name-only" { assert_compat name-only; }

@test "each fixture directory has a compat test" {
  for dir in "$FIXTURES_DIR"/*/; do
    grep -q "assert_compat $(basename "$dir");" "$BATS_TEST_FILENAME"
  done
}
