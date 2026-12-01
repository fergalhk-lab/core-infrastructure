load "$HELM_UNITTEST_LIB/helpers"
load helpers

@test "compat: name-only" { assert_compat name-only; }
@test "compat: full" { assert_compat full; }
@test "compat: service-minimal" { assert_compat service-minimal; }
@test "compat: service-internal-ingress" { assert_compat service-internal-ingress; }
@test "compat: ingress-path-prefix" { assert_compat ingress-path-prefix; }
@test "compat: ingress-path-literal" { assert_compat ingress-path-literal; }
@test "compat: healthcheck-explicit" { assert_compat healthcheck-explicit; }
@test "compat: healthcheck-disabled" { assert_compat healthcheck-disabled; }
@test "compat: jobs-iam-role" { assert_compat jobs-iam-role; }
@test "compat: initjob-retries" { assert_compat initjob-retries; }
@test "compat: secret-symbols" { assert_compat secret-symbols; }
@test "compat: env-empty-raw-value" { assert_compat env-empty-raw-value; }

@test "each fixture directory has a compat test" {
  for dir in "$FIXTURES_DIR"/*/; do
    grep -q "assert_compat $(basename "$dir");" "$BATS_TEST_FILENAME"
  done
}
