load "$HELM_UNITTEST_LIB/helpers"
load helpers

BASE="$BATS_TEST_DIRNAME/fixtures/full/values.yaml"

# A complete service, without the key under test. Overlays replace whole lists.
service_yaml() {
  cat <<YAML
    image: {repository: reg/x, tag: "1.0"}
    resources: {cpu: 100m, memory: 128Mi}
YAML
}

setup() {
  OVERLAY="$BATS_TEST_TMPDIR/overlay.yaml"
}

@test "renders no Namespace" {
  render full full --values "$BASE" | normalise >"$BATS_TEST_TMPDIR/out.json"
  jq -e 'length > 0 and all(.kind != "Namespace")' "$BATS_TEST_TMPDIR/out.json"
}

@test "release namespace reaches each object" {
  render full other --values "$BASE" | normalise >"$BATS_TEST_TMPDIR/out.json"
  jq -e 'length > 0 and all(.metadata.namespace == "other")' "$BATS_TEST_TMPDIR/out.json"
}

@test "release name does not change the output" {
  render full full --values "$BASE" | normalise >"$BATS_TEST_TMPDIR/expected.json"
  render other full --values "$BASE" | normalise >"$BATS_TEST_TMPDIR/actual.json"
  assert_same_objects "$BATS_TEST_TMPDIR/expected.json" "$BATS_TEST_TMPDIR/actual.json"
}

@test "ingressClass override reaches the Ingress" {
  render full full --values "$BASE" --set ingressClass=nginx | normalise >"$BATS_TEST_TMPDIR/out.json"
  jq -e '[.[] | select(.kind == "Ingress")] | length > 0 and all(.spec.ingressClassName == "nginx")' "$BATS_TEST_TMPDIR/out.json"
}

@test "duplicate workload name fails" {
  cat >"$OVERLAY" <<YAML
cronJobs:
  - name: api
    schedule: "0 * * * *"
$(service_yaml)
YAML
  assert_render_fails 'duplicate workload name "api"' full full --values "$BASE" --values "$OVERLAY"
}

@test "duplicate generated secret name fails" {
  cat >"$OVERLAY" <<'YAML'
generatedSecrets:
  - {name: app-key, length: 8}
  - {name: app-key, length: 16}
YAML
  assert_render_fails 'duplicate generated secret name "app-key"' full full --values "$BASE" --values "$OVERLAY"
}

@test "unknown top-level key fails" {
  echo 'servcies: []' >"$OVERLAY"
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "unknown nested key fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
    image: {repository: reg/x, tag: "1.0", digest: abc}
    resources: {cpu: 100m, memory: 128Mi}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "key with wrong letter case fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    healthCheck: {port: 9000}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "env with two sources fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, rawValue: x, fromGeneratedSecret: app-key}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "env with no source fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "ingress path with prefix and literal fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    ingress:
      port: 8080
      public:
        domain: web.example.com
        path: {prefix: /a, literal: /b}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}
