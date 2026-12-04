---
sources:
  - util/render-chart/
---

# render-chart

## Purpose

`render-chart` holds the chart config syntax and the renderer library. A chart config is a small YAML file. The renderer runs `helm template` on the chart and appends extra objects. `render-deployments` is the caller. See [../flows/rendered-manifests.md](../flows/rendered-manifests.md).

## How it works

**Chart config syntax.** The structs in `util/render-chart/config/config.go` are the authority. The keys are:

| Key | Required | Meaning |
|---|---|---|
| `name` | yes | Release name. It is also the default namespace. |
| `namespace` | no | The Helm namespace and the output directory. It must be a DNS label. It defaults to `name`. |
| `chart.source` | yes | A Helm repository URL, an OCI registry path (`oci://...`) or a local chart path. |
| `chart.version` | for remote and OCI charts | The chart version. Local charts ignore it. |
| `chart.name` | no | The chart name in the repository or under the OCI path. It defaults to `name`. |
| `values` | no | Helm values. An absent key becomes an empty map. |
| `extraObjects` | no | A list of Kubernetes objects to append to the output. |
| `syncOptions.prune` | no | A boolean. It defaults to `true`. `false` stops ArgoCD from automatically deleting objects that leave the chart output. `render-chart` ignores this field. `render-deployments` reads it with `GetPrune()`. |
| `syncOptions.respectIgnoreDifferences` | no | A boolean. It defaults to `false`. `true` adds the sync option `RespectIgnoreDifferences=true` to the Application. `render-chart` ignores this field. `render-deployments` reads it with `GetRespectIgnoreDifferences()`. |

**Parse rules.** `ParseConfig` rejects a file in these cases:

- `name` or `chart.source` is empty.
- The source is remote (a repository URL or an OCI path) and `chart.version` is empty.
- The file name without `.yaml` differs from `name`.
- `namespace` is set and is not a DNS label (`ErrInvalidNamespace`).

A source is a repository when it starts with `http://` or `https://`. It is an OCI source when it starts with `oci://`. Both are remote. Anything else is a local path.

**Local charts.** The renderer runs `helm` in the directory of the manifest. A relative `chart.source` is therefore relative to the manifest file, not to the repository root. For example, `deployments/management/capi-bootstrapper/config.yaml` points at `../../../charts/capi-bootstrapper`.

**What the renderer does.** `renderer.Render` writes the values to a temporary file. It runs `helm template <name>` with `--namespace <namespace>`, `--include-crds` and `--values`. The namespace value is the `namespace` field of the config or, by default, `name`. A repository chart adds `--repo` and `--version`. An OCI chart uses the reference `<source>/<chart name>` (one trailing slash of the source is dropped) with `--version` and without `--repo`. `helmArgs` builds the argument list. It then prints each `extraObjects` entry as an extra YAML document after a `---` line. It writes to the `io.Writer` that the caller passes.

**Dependencies of a local chart.** Before `helm template`, the renderer reads the `dependencies` in the `Chart.yaml` of a local chart. `dependencyRepositories` returns each `http://` and `https://` repository. It skips `file://` and `oci://` repositories. The renderer makes a temporary directory and sets `HELM_REPOSITORY_CONFIG` and `HELM_REPOSITORY_CACHE` to it. It adds each repository with the name `dep-0`, `dep-1` and so on. It then runs `helm dependency build` and `helm template` with the same environment. It removes the directory at the end. The Helm config of the user does not change.

The renderer does not create a Namespace. `render-deployments` does not create one either. The [namespaces chart](namespaces-chart.md) owns all Namespaces.

**Callers.** `util/render-deployments/` calls `renderer.Render` and `config.ParseConfig`. See [render-deployments.md](render-deployments.md). The shell wrapper that once added the Namespace no longer exists. `util/render-chart/main.go` is a small command that renders one config to standard output with `-config <file>`. Nothing in the repository calls it. The workflow triggers on its path, but no step runs it.

**Render one chart locally.** Use the "Render locally" command in [../../../deployments/README.md](../../../deployments/README.md). To render one config to standard output, run `go run ./util/render-chart -config <file>`. Helm must be on the `PATH`.

## Relationships

- [render-deployments.md](render-deployments.md) is the caller. It parses each config and renders it with the library.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) runs `render-deployments` for each pull request and each push to `main` that changes a trigger path.
- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) renders the first ArgoCD install by hand.
- [capi-bootstrapper.md](capi-bootstrapper.md), [cluster-chart.md](cluster-chart.md), [application-chart.md](application-chart.md), [kyverno-policies.md](kyverno-policies.md) and [teleport.md](teleport.md) are charts in this repository that a config can name as a local source.
- [namespaces-chart.md](namespaces-chart.md) is the chart that creates every Namespace.
- [go-utilities.md](go-utilities.md) covers the Go module and how to run the tests.

## Intent

- OCI sources exist because the ACK charts are published only to an OCI registry. Evidence: ACK IAM controller design specification of 2026-12-03 (not in git).
- Local chart sources let a config deploy a chart from this repository. Evidence: commit 0de4e89 added them and says how they resolve. It gives no reason. Commits 969ddf4 and 499ec45 added the first configs that use a local source.
- `renderer.Render` takes an `io.Writer` so that `render-deployments` can write each chart to a buffer. Evidence: selector-based deployments design specification of 2026-11-28 (not in git), and commit 486dea2.
- `util/render-chart/main.go` stays because it renders one config and is not specific to the old layout. Evidence: legacy migration design specification of 2026-11-28 (not in git).
- The key is `syncOptions.prune`. Its type is `*bool` and its default is `true`. Evidence: statement from the user, 2026-12-03.
- Unknown. Why the file name must equal `name`. Commit 00462b6 ("initial") added the check.
- Unknown. Why `--include-crds` is always on.

## Gotchas

- `deployments/README.md` documents the same syntax. If the two differ, `config.go` is the authority.
- `render-chart` is the render path for the first ArgoCD install, on a machine that can have no Helm repositories. It must render each wrapper chart without a `helm repo add` by the user. Evidence: statement from the coordinator, 2026-12-04.
- `chart.version` is not read for a local chart. Helm sees only the files in the directory.
- Object order in the output is helm output first, then each `extraObjects` entry.
- The namespace defaults to the release name. Two configs can share one `namespace`. Two configs with the same `name` and the same namespace in one cluster collide.
- `util/render-chart/.gitignore` ignores a built binary named `render-chart`.
