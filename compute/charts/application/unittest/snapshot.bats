load "$HELM_UNITTEST_LIB/helpers"
load helpers

@test "snapshot: name-only" { assert_fixture name-only; }
@test "snapshot: full" { assert_fixture full; }
@test "snapshot: service-minimal" { assert_fixture service-minimal; }
@test "snapshot: service-internal-ingress" { assert_fixture service-internal-ingress; }
@test "snapshot: ingress-path-prefix" { assert_fixture ingress-path-prefix; }
@test "snapshot: ingress-path-literal" { assert_fixture ingress-path-literal; }
@test "snapshot: healthcheck-explicit" { assert_fixture healthcheck-explicit; }
@test "snapshot: healthcheck-disabled" { assert_fixture healthcheck-disabled; }
@test "snapshot: jobs-iam-role" { assert_fixture jobs-iam-role; }
@test "snapshot: initjob-retries" { assert_fixture initjob-retries; }
@test "snapshot: secret-symbols" { assert_fixture secret-symbols; }
@test "snapshot: env-empty-raw-value" { assert_fixture env-empty-raw-value; }
@test "snapshot: env-from-secret" { assert_fixture env-from-secret; }
@test "snapshot: env-from-aws-secrets-manager" { assert_fixture env-from-aws-secrets-manager; }

@test "each fixture directory has a snapshot test" {
  for dir in "$FIXTURES_DIR"/*/; do
    grep -q "assert_fixture $(basename "$dir");" "$BATS_TEST_FILENAME"
  done
}
