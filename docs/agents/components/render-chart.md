---
sources:
  - util/render-chart/
  - util/render-chart.sh
  - legacy-deployments/README.md
---

# render-chart

## Purpose

`render-chart` turns one small YAML file, a helm manifest, into Kubernetes YAML. It runs `helm template` on a chart and adds a Namespace and extra objects. The pipeline and people both use it. See [../flows/rendered-manifests.md](../flows/rendered-manifests.md).

## How it works

**Helm manifest syntax.** The structs in `util/render-chart/config/config.go` are the authority. The keys are:

| Key | Required | Meaning |
|---|---|---|
| `name` | yes | Release name. It is also the namespace. |
| `chart.source` | yes | A Helm repository URL or a local chart path. |
| `chart.version` | for remote charts | The chart version. Local charts ignore it. |
| `chart.name` | no | The chart name in the repository. It defaults to `name`. |
| `values` | no | Helm values. An absent key becomes an empty map. |
| `extraObjects` | no | A list of Kubernetes objects to append to the output. |

**Parse rules.** `ParseConfig` rejects a file in these cases:

- `name` or `chart.source` is empty.
- The source is remote and `chart.version` is empty.
- The file name without `.yaml` differs from `name`.

A source is remote when it starts with `http://` or `https://`. Anything else is a local path.

**Local charts.** The renderer runs `helm` in the directory of the manifest. A relative `chart.source` is therefore relative to the manifest file, not to the repository root. For example, `legacy-deployments/management/charts/capi-argocd-bootstrapper.yaml` points at `../../../charts/capi-argocd-bootstrapper`.

**What the Go program does.** `renderer.Render` writes the values to a temporary file. It runs `helm template <name>` with `--namespace <name>`, `--include-crds` and `--values`. A remote chart adds `--repo` and `--version`. It then prints each `extraObjects` entry as an extra YAML document after a `---` line. It writes to standard output.

**What the shell wrapper adds.** `util/render-chart.sh <manifest>` does two things before the Go program runs:

- It reads `name` with `yq` and runs `kubectl create namespace <name> --dry-run=client -oyaml`. The output is the first document.
- It prints `---` and then runs `go run util/render-chart -config <manifest>`.

The Go program does not create a Namespace. A manifest rendered without the wrapper has no Namespace object.

**Render one chart locally.**

```
util/render-chart.sh legacy-deployments/management/charts/cert-manager.yaml
```

The output goes to standard output. Redirect it to a file to apply or compare it. The tools `go`, `helm`, `yq` and `kubectl` must be on the `PATH`.

## Relationships

- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) runs the wrapper for each chart on each pull request and each push to `main` that changes a trigger path.
- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) uses the wrapper to render the first ArgoCD install by hand.
- [capi-argocd-bootstrapper.md](capi-argocd-bootstrapper.md) and [cluster-chart.md](cluster-chart.md) are charts in this repository that a manifest can name as a local source.
- [go-utilities.md](go-utilities.md) covers the Go module and how to run the tests.

## Intent

- Local chart sources let a manifest deploy a chart from this repository. Evidence: commit 0de4e89 added them and says how they resolve. It gives no reason. Commits 969ddf4 and 499ec45 added the first manifests that use a local source.
- Unknown. Why the file name must equal `name`. Commit 00462b6 ("initial") added the check.
- Unknown. Why the Namespace comes from a shell wrapper and not from the Go program.
- Unknown. Why `--include-crds` is always on.

## Gotchas

- `legacy-deployments/README.md` has a "Helm manifest syntax" heading with no content. Use this page and `config.go` instead.
- The wrapper checks for `go` and `helm` only. It also needs `yq` and `kubectl`, and fails late without them.
- `chart.version` is not read for a local chart. Helm sees only the files in the directory.
- Object order in the output is helm output first, then each `extraObjects` entry.
- The release name and the namespace are the same string. Two manifests with the same `name` in one cluster collide.
- `util/render-chart/.gitignore` ignores a built binary named `render-chart`.
