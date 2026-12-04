---
sources:
  - util/render-chart/
---

# render-chart

## Purpose

`render-chart` holds the chart config syntax and the renderer library. A chart config is the `config.yaml` file of an app, with an optional `values.yaml` next to it. The renderer runs `helm template` on the chart for a local render. `render-deployments` uses only the config parser. See [render-deployments.md](render-deployments.md). See [../flows/rendered-manifests.md](../flows/rendered-manifests.md).

## How it works

**Chart config syntax.** The structs in `util/render-chart/config/config.go` are the authority. The keys are below. The parser rejects any other key, including the old `values` and `extraObjects`. The error names the key. The values of the app are in `values.yaml`, and `ParseConfig` sets `ValuesPath` to that file. `ValuesPath` is empty when the file does not exist.

| Key | Required | Meaning |
|---|---|---|
| `name` | yes | Release name. It is also the default namespace. |
| `namespace` | no | The Helm namespace and the output directory. It must be a DNS label. It defaults to `name`. |
| `chart.source` | yes | A Helm repository URL, an OCI registry path (`oci://...`) or a local chart path. |
| `chart.version` | for remote and OCI charts | The chart version. Local charts ignore it. |
| `chart.name` | no | The chart name in the repository or under the OCI path. It defaults to `name`. |
| `syncOptions.prune` | no | A boolean. It defaults to `true`. `false` stops ArgoCD from automatically deleting objects that leave the chart output. `render-chart` ignores this field. `render-deployments` reads it with `GetPrune()`. |
| `syncOptions.respectIgnoreDifferences` | no | A boolean. It defaults to `false`. `true` adds the sync option `RespectIgnoreDifferences=true` to the Application. `render-chart` ignores this field. `render-deployments` reads it with `GetRespectIgnoreDifferences()`. |

**Parse rules.** `ParseConfig` rejects a file in these cases:

- `name` or `chart.source` is empty.
- The source is remote (a repository URL or an OCI path) and `chart.version` is empty.
- The name of the directory of `config.yaml` differs from `name` (`ErrNameMismatch`).
- `namespace` is set and is not a DNS label (`ErrInvalidNamespace`).

A source is a repository when it starts with `http://` or `https://`. It is an OCI source when it starts with `oci://`. Both are remote. Anything else is a local path.

**Local charts.** The renderer runs `helm` in the directory of `config.yaml`. A relative `chart.source` is therefore relative to that directory, not to the repository root. For example, `compute/deployments/management/capi-bootstrapper/config.yaml` points at `../../../charts/capi-bootstrapper`.

**What the renderer does.** `renderer.Render` runs `helm template <name>` with `--namespace <namespace>` and `--include-crds`. It adds `--values` with the absolute `ValuesPath` only when the app has a `values.yaml`. The namespace value is the `namespace` field of the config or, by default, `name`. A repository chart adds `--repo` and `--version`. An OCI chart uses the reference `<source>/<chart name>` (one trailing slash of the source is dropped) with `--version` and without `--repo`. `helmArgs` builds the argument list. It writes the Helm output to the `io.Writer` that the caller passes.

**Dependencies of a local chart.** Before `helm template`, the renderer reads the `dependencies` in the `Chart.yaml` of a local chart. `dependencyRepositories` returns each `http://` and `https://` repository. It skips `file://` and `oci://` repositories. The renderer makes a temporary directory and sets `HELM_REPOSITORY_CONFIG` and `HELM_REPOSITORY_CACHE` to it. It adds each repository with the name `dep-0`, `dep-1` and so on. It then runs `helm dependency build` and `helm template` with the same environment. It removes the directory at the end. The Helm config of the user does not change.

The renderer does not create a Namespace. `render-deployments` does not create one either. The [namespaces chart](namespaces-chart.md) owns all Namespaces.

**Callers.** `util/render-deployments/` calls only `config.ParseConfig`. See [render-deployments.md](render-deployments.md). `util/render-chart/main.go` is a small command that renders one config to standard output with `-config <file>`. The only callers are people. The first ArgoCD install runs it (see [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md)). The workflow triggers on its path, but no step runs it.

**Render one chart locally.** Use the "Render locally" command in [../../../deployments/README.md](../../../compute/deployments/README.md). To render one app to standard output, run `go run ./util/render-chart -config compute/deployments/{group}/{app}/config.yaml`. Helm must be on the `PATH`. A local chart needs network access, because of `helm dependency build`.

## Relationships

- [render-deployments.md](render-deployments.md) parses each config with the library. It does not render a chart.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) runs `render-deployments` for each pull request and each push to `main` that changes a trigger path. ArgoCD renders the charts.
- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) renders the first ArgoCD install by hand.
- [capi-bootstrapper.md](capi-bootstrapper.md), [cluster-chart.md](cluster-chart.md), [application-chart.md](application-chart.md), [kyverno-policies.md](kyverno-policies.md) and [teleport.md](teleport.md) are charts in this repository that a config can name as a local source.
- [namespaces-chart.md](namespaces-chart.md) is the chart that creates every Namespace.
- [go-utilities.md](go-utilities.md) covers the Go module and how to run the tests.

## Intent

- OCI sources exist because the ACK charts are published only to an OCI registry. Evidence: ACK IAM controller design specification of 2026-12-03 (not in git).
- Local chart sources let a config deploy a chart from this repository. Evidence: commit 0de4e89 added them and says how they resolve. It gives no reason. Commits 969ddf4 and 499ec45 added the first configs that use a local source.
- `renderer.Render` took an `io.Writer` so that `render-deployments` could write each chart to a buffer. `render-deployments` no longer renders charts. Evidence: selector-based deployments design specification of 2026-11-28 (not in git), and commit 486dea2.
- `util/render-chart/main.go` stays for local renders, because the first ArgoCD install needs it. `render-chart` no longer appends `extraObjects`, because wrapper charts hold the extra objects. Evidence: design specification of 2026-12-04 (not in git).
- The key is `syncOptions.prune`. Its type is `*bool` and its default is `true`. Evidence: statement from the user, 2026-12-03.
- Unknown. Why the file name must equal `name`. Commit 00462b6 ("initial") added the check.
- Unknown. Why `--include-crds` is always on.

## Gotchas

- `compute/deployments/README.md` documents the same syntax. If the two differ, `config.go` is the authority.
- `render-chart` is the render path for the first ArgoCD install, on a machine that can have no Helm repositories. It must render each wrapper chart without a `helm repo add` by the user. Evidence: a call by the designer during implementation, 2026-12-04.
- `chart.version` is not read for a local chart. Helm sees only the files in the directory.
- `render-chart` needs network access for a local chart that has dependencies, because `helm dependency build` downloads them.
- The namespace defaults to the release name. Two configs can share one `namespace`. Two configs with the same `name` and the same namespace in one cluster collide.
- `util/render-chart/.gitignore` ignores a built binary named `render-chart`.
