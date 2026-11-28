---
sources:
  - util/render-deployments/
  - deployments/meta.yaml
  - deployments/README.md
---

# render-deployments

## Purpose

`render-deployments` turns `deployments/` into the files that ArgoCD reads from `fergalhk-lab/k8s-deployments`. For each group it writes one ApplicationSet and one manifest for each app. [../../../deployments/README.md](../../../deployments/README.md) documents the source layout, the `meta.yaml` fields and the output layout. This page does not repeat it.

## How it works

**Entry point.** `go run ./util/render-deployments -deployments <dir> -output <dir>`. Both flags are required. `main.go` loads `meta.yaml` and then calls `render.Group` for each group in file order. It stops at the first error.

**Group and selector model.** A group is a directory name in `deployments/` and an entry in `meta.yaml`. Its `clusterSelector` is copied unchanged into the ApplicationSet. The pipeline never names a cluster. Only the selector binds a group to clusters. All clusters in a group get identical manifests.

**What the loader checks.** `meta.Load` calls `Parse` and then `CheckDirs`. The rules are in `meta/meta.go`, and the README summarises them. Two details are not in the README summary:

- `CheckDirs` ignores plain files in `deployments/`.
- A missing `clusterSelector` fails with the error "clusterSelector is required".

**Output.** `render.Group` writes `appsets/{group}.yaml` first. It then reads `{group}/charts/` in sorted order. A missing group or `charts/` directory is not an error. Any entry that is not a regular `.yaml` file is an error. For each chart, `renderApp` parses the config and writes `groups/{group}/{namespace}/{app}/manifest.yaml`. The namespace is `GetNamespace()` of the config. The file holds the chart output and the `extraObjects`. The renderer writes no Namespace.

**The ApplicationSet.** `appset/appset.go` builds a Go map and marshals it. It does not use a text template, because the output holds `{{ }}` strings of its own.

- The name is the group name, in the `argocd` namespace.
- A matrix generator joins two generators. The `clusters` generator applies the group selector. The `git` generator lists `groups/{group}/*/*` in `k8s-deployments` at `HEAD`.
- Each pair becomes an Application named `{group}-{cluster}-{app}`. The namespace is the third path segment. The destination is the server of the cluster.
- The sync policy is automated with `prune` and `selfHeal`, and `ServerSideApply=true`. It also has a retry, because an app can sync before the `namespaces` Application creates its namespace. See [namespaces-chart.md](namespaces-chart.md). The numbers are in `appset.go`. `preserveResourcesOnDeletion` is true.
- `goTemplateOptions` sets `missingkey=error`. A missing template key fails the sync of the ApplicationSet.
- `RepoURL` is a constant in `appset.go`.

**Reuse of the renderer.** `main.go` passes `renderer.Render` from `util/render-chart/renderer` as a `render.ChartFunc`. The `render` package uses `config.ParseConfig` from `util/render-chart/config`. The renderer takes an `io.Writer`, so `render` writes each chart to a buffer. See [render-chart.md](render-chart.md).

## Relationships

- [render-chart.md](render-chart.md) covers the chart config syntax and the renderer that this program calls.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) runs this program in the workflow and explains how ArgoCD reads the output.
- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) explains the `cluster-type` label that the `management` group selects, and the first ArgoCD install that uses this program.
- [namespaces-chart.md](namespaces-chart.md) covers the chart that creates the namespaces that the Applications use.
- [go-utilities.md](go-utilities.md) lists the program with the other utilities.

## Intent

- A group binds to clusters by label selector, because one cluster per directory does not scale to more clusters. Evidence: selector-based deployments design specification of 2026-11-28 (not in git), and commit 486dea2.
- The pipeline renders the ApplicationSets. ArgoCD cannot create ApplicationSets from a parent ApplicationSet, because an ApplicationSet can only create Applications. Approach A also supports a full label selector with `matchExpressions`. The owner picked approach A and rejected a single matrix ApplicationSet. Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The ApplicationSet is a Go data structure and not a template. Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The loader rejects an empty selector and an unlisted directory. The designer chose these. Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The ApplicationSet name, the Application name pattern and `preserveResourcesOnDeletion: true` are the owner's decisions. Evidence: selector-based deployments design specification of 2026-11-28 (not in git). It gives no reason for the last one.
- The program keeps the render logic in one place. The README also documents the same command for local use. Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The renderer once wrote each Namespace with the annotation `Prune=false`. That annotation was a migration step. It protected the Namespaces while they moved to one Application. The renderer no longer writes a Namespace. The [namespaces chart](namespaces-chart.md) now holds the protection. Evidence: shared namespaces design specification of 2026-11-28 (not in git).
- The namespace of an Application comes from the path. The owner selected this on 2026-11-28. Evidence: statement from the user, 2026-11-28.
- Unknown. Why all clusters of a group get identical manifests. The specification says the owner will address cluster-specific configuration when it becomes necessary.

## Gotchas

- A group in `meta.yaml` with no directory still gets an ApplicationSet. It deploys nothing.
- Removing a group from `meta.yaml` removes its ApplicationSet from the output. ArgoCD then deletes its Applications. The workloads stay.
- Application names include the cluster name. Two clusters that match the selector get one Application each for every app.
- A render failure in one chart stops the whole run. The groups after it are not written.
- Rendering needs `helm` on the `PATH`. Remote charts also need network access.
