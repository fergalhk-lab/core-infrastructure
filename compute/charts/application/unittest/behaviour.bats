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

# render_json <release> <namespace> <output.json> [helm args...]
# Renders to a file first. A failed render then fails the test; a pipe would hide it.
render_json() {
  local release="$1" namespace="$2" out="$3"
  shift 3
  render "$release" "$namespace" "$@" >"$out.yaml"
  normalise <"$out.yaml" >"$out"
}

setup() {
  OVERLAY="$BATS_TEST_TMPDIR/overlay.yaml"
}

@test "renders no Namespace" {
  render_json full full "$BATS_TEST_TMPDIR/out.json" --values "$BASE"
  jq -e 'length > 0 and all(.kind != "Namespace")' "$BATS_TEST_TMPDIR/out.json"
}

@test "release namespace reaches each object" {
  render_json full other "$BATS_TEST_TMPDIR/out.json" --values "$BASE"
  jq -e 'length > 0 and all(.metadata.namespace == "other")' "$BATS_TEST_TMPDIR/out.json"
}

@test "release name sets the part-of label" {
  render_json other full "$BATS_TEST_TMPDIR/out.json" --values "$BASE"
  jq -e 'length > 0 and all(.metadata.labels["app.kubernetes.io/part-of"] == "other")' "$BATS_TEST_TMPDIR/out.json"
}

@test "name value fails" {
  echo 'name: full' >"$OVERLAY"
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "ingressClass override reaches the Ingress" {
  render_json full full "$BATS_TEST_TMPDIR/out.json" --values "$BASE" --set ingressClass=nginx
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

@test "env with fromSecret and a second source fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, rawValue: x, fromSecret: {name: s, key: k}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "fromSecret without key fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromSecret: {name: s}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "fromSecret without name fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromSecret: {key: k}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "fromSecret with an unknown key fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromSecret: {name: s, key: k, optional: true}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "fromSecret with an empty name fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromSecret: {name: "", key: k}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "fromSecret with an empty key fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromSecret: {name: s, key: ""}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "env with fromAWSSecretsManager and a second source fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, rawValue: x, fromAWSSecretsManager: {secret: s}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "fromAWSSecretsManager without secret fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromAWSSecretsManager: {key: k}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "fromAWSSecretsManager with an unknown key fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromAWSSecretsManager: {secret: s, version: v}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "fromAWSSecretsManager with an empty secret fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromAWSSecretsManager: {secret: ""}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "fromAWSSecretsManager with an empty key fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromAWSSecretsManager: {secret: s, key: ""}}
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}

@test "generated secret name that equals an AWS Secrets Manager secret name fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    env:
      - {name: A, fromAWSSecretsManager: {secret: s}}
generatedSecrets:
  - {name: web-aws-secrets-manager, length: 8}
YAML
  assert_render_fails 'generated secret name "web-aws-secrets-manager" equals the AWS Secrets Manager secret of workload "web"' full full --values "$BASE" --values "$OVERLAY"
}

@test "workload without fromAWSSecretsManager renders no ExternalSecret for it" {
  render_json full full "$BATS_TEST_TMPDIR/out.json" --values "$BASE"
  jq -e 'length > 0 and all(.metadata.name | endswith("-aws-secrets-manager") | not)' "$BATS_TEST_TMPDIR/out.json"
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

@test "explicit null fails" {
  cat >"$OVERLAY" <<YAML
services:
  - name: web
$(service_yaml)
    ingress: null
YAML
  assert_schema_rejects full full --values "$BASE" --values "$OVERLAY"
}
