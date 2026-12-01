---
sources:
  - charts/application/
---

# application chart

## Purpose

The `application` chart accepts a `deployer` config file as its values and renders the same workloads. `deployer` is the Go tool in `github.com/fergalhk-lab/deployer`. The chart lets a config in `deployments/` deploy an application like any other local chart. See [render-chart.md](render-chart.md).

## How it works

**Values.** The values are the `Config` struct of `deployer`, key for key. The top-level keys are `name`, `generatedSecrets`, `services`, `initJobs` and `cronJobs`. The chart adds one key, `ingressClass`. Its default is in `charts/application/values.yaml`. `name` is required and has no default.

**Objects.** For the same input, the chart writes these objects.

| Input | Objects |
|---|---|
| each `generatedSecrets` entry | Password and ExternalSecret |
| each `services` entry | ServiceAccount and Deployment. Service when `ingress` is set. Ingress when `ingress.public` is set. |
| each `initJobs` entry | ServiceAccount and Job |
| each `cronJobs` entry | ServiceAccount and CronJob |

The chart renders no Namespace. The [namespaces chart](namespaces-chart.md) owns all Namespaces.

**Templates.** Each file in `charts/application/templates/` loops over one list and calls helpers. `_helpers.tpl` holds each rule once, in a named template. A comment on each helper names the `deployer` function that it replaces. The workload kinds share the container, the pod spec and the pod template.

**Schema.** `values.schema.json` mirrors the `deployer` types. Every object has `additionalProperties: false`, except that the root also allows `global`. A wrong key, a wrong type, a missing required field, an `env` entry with two sources or none, and a `path` with both `prefix` and `literal` fail at render time.

**Name checks.** `templates/validate.yaml` calls the `application.validateNames` helper. It calls `fail` when two entries across `services`, `initJobs` and `cronJobs` share a name. It does the same for two `generatedSecrets` entries.

**Compatibility.** Compatibility means equal output after normalisation. Objects match by `kind` and `metadata.name`. The normaliser is `lib/normalise.sh` of [helm-unittest.md](helm-unittest.md). The tests render each fixture with the release name and the namespace both equal to `name`.

**Deliberate differences.** These are the only differences from the output of `deployer`. Any other difference is a defect.

1. The chart renders no Namespace.
2. `app.kubernetes.io/managed-by` is `Helm`, not `deployer`.
3. The namespace of each object is `.Release.Namespace`, not the `name` value. The renderer passes `--namespace`, and it defaults to `name`, so the default result is equal. `name` still sets the `app.kubernetes.io/part-of` label.
4. `ingressClass` is a value. The default is `traefik`, which `deployer` sets in `main.go`.
5. The schema is strict. Input that `deployer` accepts with a hidden mistake fails. This includes a key with a null value inside an entry of `services`, `initJobs`, `cronJobs` or `generatedSecrets`. `deployer` treats that key as absent.
6. Duplicate workload names fail, and so do duplicate generated secret names. `deployer` writes two objects with one name.
7. Keys are case-sensitive. The chart accepts only the spelling of the JSON tag in `config.go`, for example `healthcheck` and `iamRoleARN`.

`charts/application/unittest/deployer-differences.jq` applies differences 1 and 2 to the frozen output. It also removes the empty `status` and a `noUpper: false` that the Go marshaller writes and the chart does not.

**Tests.** `charts/application/unittest/` holds BATS tests that the [harness](helm-unittest.md) runs.

- `compat.bats` has one test for each directory in `fixtures/`. Each fixture has `values.yaml`, which is a `deployer` config, and `expected.yaml`, which is the raw `deployer` output. One more test checks that each fixture has a test.
- `behaviour.bats` covers what fixtures cannot show: no Namespace, the release namespace on each object, a release name that changes nothing, the `ingressClass` override, the name checks, unknown keys, the wrong letter case, the schema rules for `env` and `path`, and an explicit null in an entry.
- `helpers.bash` defines `assert_compat <case>`.
- `fixtures/DEPLOYER_COMMIT` holds the commit of `deployer` that made `expected.yaml`.
- `update-fixtures.sh <deployer-checkout>` writes each `expected.yaml`. It stops when the checkout is not at the commit in `DEPLOYER_COMMIT`. A person runs it. CI does not.

The tests need no `deployer` binary. They compare against the frozen output.

## Relationships

- [helm-unittest.md](helm-unittest.md) is the harness that runs the tests.
- [render-chart.md](render-chart.md) renders a config that names this chart as a local source. No config in `deployments/` uses the chart yet.
- [namespaces-chart.md](namespaces-chart.md) creates the namespace of an application.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) explains how the output reaches the clusters.

## Intent

- The chart exists because `deployer` gives typed config but is cumbersome to deploy with, for example with ArgoCD. Evidence: statement from the user, 2026-12-01.
- The chart keeps backwards compatibility with `deployer`. Compatibility means equal output after normalisation, not equal bytes. Evidence: statement from the user, 2026-12-01.
- The schema is strict. It can reject input that `deployer` accepts. Evidence: statement from the user, 2026-12-01.
- The tests use frozen `deployer` output, so that they need no `deployer` binary and keep working if `deployer` goes. Evidence: statement from the user, 2026-12-01.
- The owner approved the deliberate differences 1 to 4, 6 and 7, which the designer proposed. Evidence: statement from the user, 2026-12-01.
- The chart adds no feature that `deployer` lacks, except `ingressClass`. Evidence: the application chart design specification of 2026-12-01 (not in git).
- The chart is a local source and is not published to a chart repository. Evidence: the application chart design specification of 2026-12-01 (not in git).
- The `fromGeneratedSecret` value need not name a `generatedSecrets` entry, because `deployer` does not check it. Evidence: the application chart design specification of 2026-12-01 (not in git). The specification marks this as a call by the designer.

## Gotchas

- A person must add the namespace of an application to `deployments/common/charts/namespaces.yaml`. The chart renders no Namespace, so an unlisted namespace fails at sync time.
- Fixtures must use canonical quantities, for example `100m`, `1` and `128Mi`. `deployer` writes the canonical form, for example `1` for `1000m`. The chart writes the string as given, so a non-canonical value makes the text differ.
- A new feature that `deployer` does not have needs a fixture with a hand-reviewed `expected.yaml`. `update-fixtures.sh` cannot make it, because `deployer` has no such feature.
- `deployer` matches keys without regard to case, and the chart does not. A config with `healthCheck` or `iamRoleArn` works in `deployer` and needs an edit for the chart.
- No template reads `.Release.Name`. The release name does not change the output. The `name` value sets the `part-of` label.
- Zero and empty values are meaningful. `healthcheck.port: 0` removes the probe. `maxRetries: 0`, `symbols: false` and `rawValue: ""` are valid. The helpers test for the key with `hasKey`.
- The Go marshaller writes empty fields, such as `status` and `loadBalancer: {}`, that the chart does not write. The normaliser removes null values and empty objects, and the filter removes `status`.
- The chart keeps `unittest/` out of the packaged chart through `.helmignore`.
- `deployer` treats a key with a null value as absent, for example `ingress: null` or a bare `env:`. The chart rejects a null inside an entry of `services`, `initJobs`, `cronJobs` and `generatedSecrets`. Remove the key instead. This is part of deliberate difference 5. The test `explicit null fails` records it.
