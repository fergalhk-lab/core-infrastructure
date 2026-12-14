---
sources:
  - compute/charts/application/
---

# application chart

## Purpose

The `application` chart accepts a `deployer` config file as its values and renders the same workloads. `deployer` is the Go tool in `github.com/fergalhk-lab/deployer`. The chart lets a config in `compute/deployments/` deploy an application like any other local chart. See [render-chart.md](render-chart.md).

## How it works

**Values.** The values are the `Config` struct of `deployer` without `name`. The top-level keys are `generatedSecrets`, `services`, `initJobs` and `cronJobs`. The chart adds three things to the `deployer` config. The first is the key `ingressClass`. Its default is in `compute/charts/application/values.yaml`. The second is the `fromSecret` source of an `env` entry. It names a Secret and a key of that Secret. The chart does not create the Secret and does not check that it exists. The third is the `fromAWSSecretsManager` source of an `env` entry. It has the field `secret`, which is the name of a secret in AWS Secrets Manager, and the optional field `key`, which is a JSON property in that secret. When `key` is absent, the env var gets the whole secret value. The chart creates the Secret through an ExternalSecret that uses the ClusterSecretStore `aws-secrets-manager`. The chart does not create the ClusterSecretStore.

**Objects.** For the same input, the chart writes these objects.

| Input | Objects |
|---|---|
| each `generatedSecrets` entry | Password and ExternalSecret |
| each `services` entry | ServiceAccount and Deployment. Service when `ingress` is set. Ingress when `ingress.public` is set. |
| each `initJobs` entry | ServiceAccount and Job |
| each `cronJobs` entry | ServiceAccount and CronJob |
| each workload with one or more `fromAWSSecretsManager` entries | ExternalSecret named `<workload>-aws-secrets-manager` |

The chart renders no Namespace. The [namespaces chart](namespaces-chart.md) owns all Namespaces.

**IAM role.** When a workload has `iamRoleARN`, the chart sets the annotation `eks.amazonaws.com/role-arn` on the ServiceAccount of that workload. This applies to services, `initJobs` and `cronJobs`. The chart adds no AWS environment variable, no token volume and no volume mount. The [pod identity webhook](pod-identity-webhook.md) adds them to each new pod. A workload without `iamRoleARN` gets a ServiceAccount with no `annotations` key.

**Templates.** Each file in `compute/charts/application/templates/` loops over one list and calls helpers. `_helpers.tpl` holds each rule once, in a named template. The workload kinds share the container, the pod spec and the pod template.

**Schema.** `values.schema.json` mirrors the `deployer` types. Every object has `additionalProperties: false`, except that the root also allows `global`. These inputs fail at render time. A wrong key fails. A wrong type fails. A missing required field fails. An `env` entry that does not have exactly one of its four sources fails. A `path` with both `prefix` and `literal` fails.

**Name checks.** `templates/validate.yaml` calls the `application.validateNames` helper. It calls `fail` when two entries across `services`, `initJobs` and `cronJobs` share a name. It does the same for two `generatedSecrets` entries. It also calls `fail` when a `generatedSecrets` name equals `<workload>-aws-secrets-manager` of a workload that has a `fromAWSSecretsManager` entry.

**Moving from `deployer`.** No test checks compatibility with `deployer`. The chart has its own tests. A person who moves a `deployer` config to the chart must know these ten deliberate differences. At commit 59ed05b the chart output equalled the `deployer` output after normalisation, apart from differences 1 to 7. Difference 8 came later. Difference 9 came on 2026-12-03. Difference 10 came on 2026-12-14.

1. The chart renders no Namespace.
2. `app.kubernetes.io/managed-by` is `Helm`, not `deployer`.
3. The namespace of each object is `.Release.Namespace`, not the `name` of the `deployer` config. The renderer passes the `name` of the [render-chart](render-chart.md) config as the release name and as the default namespace, so the default result is equal.
4. `ingressClass` is a value. The default is `traefik`, which `deployer` sets in `main.go`.
5. The schema is strict. Input that `deployer` accepts with a hidden mistake fails. This includes a key with a null value inside an entry of `services`, `initJobs`, `cronJobs` or `generatedSecrets`. `deployer` treats that key as absent.
6. Duplicate workload names fail, and so do duplicate generated secret names. `deployer` writes two objects with one name.
7. Keys are case-sensitive. The chart accepts only the spelling of the JSON tag in `config.go`, for example `healthcheck` and `iamRoleARN`.
8. The chart has no `name` value. The release name sets the `app.kubernetes.io/part-of` label. The schema rejects a config that sets `name`.
9. The chart accepts `fromSecret` in an `env` entry, which `deployer` does not have. A config that uses it does not work in `deployer`.
10. The chart accepts `fromAWSSecretsManager` in an `env` entry, which `deployer` does not have. A config that uses it does not work in `deployer`.

**Tests.** `compute/charts/application/unittest/` holds BATS tests that the [harness](helm-unittest.md) runs.

- `snapshot.bats` has one test for each of the 14 directories in `fixtures/`. Each fixture has `values.yaml` and `expected.yaml`. `expected.yaml` is the raw `helm template` output of the chart itself. The test renders `values.yaml` with the release name and the namespace both equal to the fixture directory name, and compares the text with `expected.yaml`. One more test checks that each fixture has a test.
- `behaviour.bats` covers what fixtures cannot show. It tests that the chart renders no Namespace. It tests the release namespace on each object and the release name on the `part-of` label. It tests that a `name` value fails and that the `ingressClass` override works. It tests the name checks, unknown keys and the wrong letter case. It tests the schema rules for `env`, including the rules for `fromSecret` and `fromAWSSecretsManager`, and the schema rules for `path`. It tests that a generated secret name cannot equal the name of an ExternalSecret for AWS Secrets Manager. It tests that a workload without `fromAWSSecretsManager` gets no such ExternalSecret. It tests an explicit null in an entry.
- `helpers.bash` defines `assert_fixture <case>`. It calls `assert_snapshot` of the harness.

To write the `expected.yaml` files again, run `util/helm-unittest/run-in-docker.sh --update-snapshots` from the root of the repository. Read the diff of each file before you commit it.

## Relationships

- [pod-identity-webhook.md](pod-identity-webhook.md) reads the ServiceAccount annotation and gives the pod its AWS credentials.
- [helm-unittest.md](helm-unittest.md) is the harness that runs the tests.
- [render-chart.md](render-chart.md) renders a config that names this chart as a local source. The config `compute/deployments/apps/billsplit/config.yaml` uses the chart.
- [firewall-sync.md](firewall-sync.md) is a second config that uses the chart. The config is in `compute/deployments/management/firewall-sync/`. The wrapper chart `compute/charts/firewall-sync/` has this chart as its dependency.
- [namespaces-chart.md](namespaces-chart.md) creates the namespace of an application.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) explains how the output reaches the clusters.

## Intent

- The chart exists because `deployer` gives typed config but is cumbersome to deploy with, for example with ArgoCD. Evidence: statement from the user, 2026-12-01.
- The chart keeps backwards compatibility with `deployer`. Compatibility means equal output after normalisation, not equal bytes. Evidence: statement from the user, 2026-12-01. This is a design aim. No test checks it now.
- The schema is strict. It can reject input that `deployer` accepts. Evidence: statement from the user, 2026-12-01.
- The owner first chose tests against frozen `deployer` output, and replaced them on the same day with snapshots that the chart owns. The chart needs no compatibility tests. Evidence: statement from the user, 2026-12-01.
- The first snapshots came from a commit at which the chart output equalled `deployer` output after normalisation. Evidence: commit 59ed05b, where the compatibility tests passed.
- The owner approved the deliberate differences 1 to 4, 6 and 7, which the designer proposed. Evidence: statement from the user, 2026-12-01.
- The chart has no `name` value. The release name replaces it, and the owner accepted that a `deployer` config needs this one edit. Evidence: statement from the user, 2026-12-01.
- The chart can add features that `deployer` lacks. An earlier statement on this page said the opposite, and it was wrong. Evidence: statement from the user, 2026-12-03.
- The chart sets the IAM role as a ServiceAccount annotation and leaves the pod wiring to the webhook. Evidence: statement from the user, 2026-12-04.
- The chart is a local source and is not published to a chart repository. Evidence: the application chart design specification of 2026-12-01 (not in git).
- The `fromGeneratedSecret` value need not name a `generatedSecrets` entry, because `deployer` does not check it. Evidence: the application chart design specification of 2026-12-01 (not in git). The specification marks this as a call by the designer.
- The chart has the `fromAWSSecretsManager` env source, so that an app can read AWS Secrets Manager without a wrapper chart. Evidence: statement from the user, 2026-12-14.
- Each workload gets its own ExternalSecret, and `key` is optional. Evidence: the design specification of 2026-12-14 (not in git), approved by the user. The specification marks these as calls by the designer.

## Gotchas

- A pod that starts before the webhook sees a new annotation has no AWS credentials. Delete the pod, or run `kubectl rollout restart` on its workload. A container restart does not help.
- The chart has no volume input. If a person adds one, it must not mount a volume at `/var/run/secrets/eks.amazonaws.com/serviceaccount`.
- A person must add the namespace of an application to `compute/deployments/common/namespaces/values.yaml`. The chart renders no Namespace, so an unlisted namespace fails at sync time.
- A snapshot passes by definition after a person regenerates it. A change to a template needs a read of the diff of each `expected.yaml`.
- `deployer` matches keys without regard to case, and the chart does not. A config with `healthCheck` or `iamRoleArn` works in `deployer` and needs an edit for the chart.
- The release name sets the `part-of` label. The renderer makes the release name equal to the `name` of the [render-chart](render-chart.md) config and to its file name.
- Zero and empty values are meaningful. `healthcheck.port: 0` removes the probe. `maxRetries: 0`, `symbols: false` and `rawValue: ""` are valid. The helpers test for the key with `hasKey`.
- `compute/charts/firewall-sync/Chart.yaml` pins the `file://../application` dependency to the exact version in `compute/charts/application/Chart.yaml`. A version change in `compute/charts/application/Chart.yaml` needs the same change in `compute/charts/firewall-sync/Chart.yaml`. It also needs a new `Chart.lock` from `helm dependency update compute/charts/firewall-sync`. Otherwise the dependency build fails in ArgoCD and in `render-chart`.
- The chart keeps `unittest/` out of the packaged chart through `.helmignore`.
- `deployer` treats a key with a null value as absent, for example `ingress: null` or a bare `env:`. The chart rejects a null inside an entry of `services`, `initJobs`, `cronJobs` and `generatedSecrets`. Remove the key instead. This is part of deliberate difference 5. The test `explicit null fails` records it.
- The ExternalSecret for `fromAWSSecretsManager` needs the ClusterSecretStore `aws-secrets-manager` in the cluster. The External Secrets role must be able to read the secret.
