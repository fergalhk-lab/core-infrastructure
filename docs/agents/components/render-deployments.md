---
sources:
  - util/render-deployments/
  - deployments/meta.yaml
  - deployments/README.md
---

# render-deployments

## Purpose

`render-deployments` turns `deployments/` into the files that ArgoCD reads from `fergalhk-lab/k8s-deployments`. For each app it writes one ApplicationSet and one manifest. [../../../deployments/README.md](../../../deployments/README.md) documents the source layout, the `meta.yaml` fields and the output layout. This page does not repeat it.

## How it works

**Entry point.** `go run ./util/render-deployments -deployments <dir> -output <dir>`. Both flags are required. `main.go` loads `meta.yaml` and then calls `render.Group` for each group in file order. It stops at the first error.

**Group and selector model.** A group is a directory name in `deployments/` and an entry in `meta.yaml`. Its `clusterSelector` is copied unchanged into each ApplicationSet of the group. The pipeline never names a cluster. Only the selector binds a group to clusters. All clusters in a group get identical manifests.

**What the loader checks.** `meta.Load` calls `Parse` and then `CheckDirs`. The rules are in `meta/meta.go`, and the README summarises them. Two details are not in the README summary:

- `CheckDirs` ignores plain files in `deployments/`.
- The loader does not check the content of `clusterSelector`. A missing, empty or unknown-key selector passes. The `common` group in `meta.yaml` has an empty selector.

**Output.** `render.Group` reads `{group}/charts/` in sorted order. A missing group or `charts/` directory is not an error. The program skips an entry that is not a regular `.yaml` file. A directory is an error. For each chart, `renderApp` parses the config and checks the ApplicationSet name. It then writes `groups/{group}/{namespace}/{app}/manifest.yaml` and `appsets/{group}-{app}.yaml`. The namespace is `GetNamespace()` of the config. The manifest holds the chart output and the `extraObjects`. The renderer writes no Namespace. A group with no charts gets no ApplicationSet.

**The duplicate name check.** Two different pairs of group and app can give the same name `{group}-{app}`. For example, group `a-b` with app `c` and group `a` with app `b-c` both give `a-b-c`. `main.go` makes one `seen` map for the whole run and passes it to each `render.Group` call. The map holds each ApplicationSet name and the `group/app` that produced it. `renderApp` checks the map after it parses the config and before it renders the chart. On a clash it returns an error that names the ApplicationSet name and both sources.

**The ApplicationSet.** `appset/appset.go` builds a Go map and marshals it. It does not use a text template, because the output holds `{{ }}` strings of its own.

- The name is `{group}-{app}`, in the `argocd` namespace.
- The only generator is `clusters`. It applies the group selector. There is no `git` generator.
- Each matched cluster becomes an Application named `{group}-{cluster}-{app}`. The source path is `groups/{group}/{namespace}/{app}` in `k8s-deployments` at `HEAD`. Both the path and the destination namespace are fixed strings that the program writes at render time. The destination server is the server of the cluster.
- The sync policy is automated with `prune` and `selfHeal`, and has the sync option `ServerSideApply=true`. The program adds `RespectIgnoreDifferences=true` only when the chart config sets `syncOptions.respectIgnoreDifferences: true`. With this option, a sync keeps the live value of each field that an `ignoreDifferences` rule names. For an array path, the sync keeps the complete live array. The `HetznerCluster` rule in `deployments/management/charts/argocd.yaml` needs the option, because the provider fills the control plane host. The option is not global. The `ExternalSecret` rule in the same file uses array paths under `.spec.data`. With the option, a change to `spec.data` of an existing ExternalSecret does not reach the cluster. This effect is inferred from the Argo CD source (`normalizeTargetResources` in `controller/sync.go`). It was not tested on a cluster. The value of `prune` is `GetPrune()` of the chart config. It is true when `syncOptions.prune` is absent. It also has a retry, because an app can sync before the `namespaces` Application creates its namespace. See [namespaces-chart.md](namespaces-chart.md). The numbers are in `appset.go`. `preserveResourcesOnDeletion` is true.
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
- The pipeline renders the ApplicationSets. ArgoCD cannot create ApplicationSets from a parent ApplicationSet, because an ApplicationSet can only create Applications. Approach A also supports a full label selector with `matchExpressions`. The owner picked approach A and rejected a single matrix ApplicationSet. A later change replaced the matrix ApplicationSet of each group with one ApplicationSet for each app (see below). Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The ApplicationSet is a Go data structure and not a template. Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The specification of 2026-11-28 chose that the loader rejects an empty selector and an unlisted directory. The designer chose these. The code rejects an unlisted directory. The code does not reject an empty or missing selector, and `meta_test.go` accepts both. The reason for the difference is unknown. Evidence: selector-based deployments design specification of 2026-11-28 (not in git), `util/render-deployments/meta/meta.go` and `util/render-deployments/meta/meta_test.go`.
- The Application name pattern and `preserveResourcesOnDeletion: true` are the owner's decisions. Evidence: selector-based deployments design specification of 2026-11-28 (not in git). It gives no reason for the last one.
- The ApplicationSet name `{group}-{app}` and the flat `appsets/` directory are calls of the designer. The owner approved the design. Evidence: per-app ApplicationSets design specification of 2026-12-03 (not in git).
- The program keeps the render logic in one place. The README also documents the same command for local use. Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The renderer once wrote each Namespace with the annotation `Prune=false`. That annotation was a migration step. It protected the Namespaces while they moved to one Application. The renderer no longer writes a Namespace. The [namespaces chart](namespaces-chart.md) now holds the protection. Evidence: shared namespaces design specification of 2026-11-28 (not in git).
- The namespace of an Application came from the path on 2026-11-28. The owner selected this. Evidence: statement from the user, 2026-11-28.
- The namespace of an Application now comes from the chart config at render time. The program writes it into the ApplicationSet of the app. Evidence: statement from the user, 2026-12-03.
- The owner moved from one ApplicationSet for each group to one ApplicationSet for each app, so that one app can have its own settings. The first such setting is `syncOptions.prune`. Evidence: statement from the user, 2026-12-03.
- The owner chose the cutover option "merge". The new ApplicationSets generate Applications with the same names as the old ones. ArgoCD replaces the Applications and the workloads stay. Evidence: statement from the user, 2026-12-03.
- The ArgoCD source shows no path that deletes a workload or a Namespace at the cutover. This holds only if no live Application has a leftover `resources-finalizer`. The source of the ArgoCD version that `deployments/management/charts/argocd.yaml` installs (a chart that carries ArgoCD v3.3.6 at the time of writing) gave these answers. An agent read the source and did not test them against a live cluster. Evidence: research report of 2026-12-03 (not in git).
  - While the old ApplicationSet owns an Application, the new ApplicationSet cannot take it. The new ApplicationSet logs an error for that Application and does not change it. The controller sets the error condition on the new ApplicationSet. Other Applications of the new ApplicationSet are still processed. The source shows this.
  - After the old ApplicationSet and its Applications are gone, the new ApplicationSet creates them again without a manual step. The retry depends on the error backoff of the controller. This is inferred. The research did not check which generators the requeue code applies to. An ApplicationSet with only a `clusters` generator possibly has no periodic requeue. This is not checked. The deletion of an Application does not itself wake the new ApplicationSet. If an Application is missing after approximately 20 minutes, restart the `argocd-applicationset-controller` Deployment to force a reconcile.
  - The deletion of the old Applications deletes no workload and no Namespace. The template adds no `resources-finalizer`, because `preserveResourcesOnDeletion` is true. The source shows this for the template. A live Application can still carry a finalizer from before, and the research did not check it. The Kubernetes garbage collector deletes the Application objects when the old ApplicationSet goes. The garbage collector step is inferred.
  - Not checked: whether a live Application still has a `resources-finalizer` from before `preserveResourcesOnDeletion` was set. Check it with `kubectl get applications -n argocd -o json | jq '.items[] | {name:.metadata.name, f:.metadata.finalizers}'` before the cutover.
  - At the cutover, the new Applications should have the same destination and `prune` value as the old ones. The research did not check what happens if they differ.
  - The `namespaces` Application is the one exception, because its `prune` value changes from `true` to `false` in the same merge.
- `RespectIgnoreDifferences=true` is an option of each chart config and is off by default. A global option would stop changes to `spec.data` of each existing ExternalSecret, because the `ExternalSecret` ignore rule uses array paths. Evidence: final review of branch fix/hetzner-chart-v1beta2, 2026-12-03.
- Unknown. Why all clusters of a group get identical manifests. The specification says the owner will address cluster-specific configuration when it becomes necessary.

## Gotchas

- A group in `meta.yaml` with no directory, or with no charts, gets no ApplicationSet. It deploys nothing.
- Removing a group from `meta.yaml`, or removing an app, removes the ApplicationSet from the output. ArgoCD then deletes its Applications. The workloads stay.
- A rename of an app or a group gives a new ApplicationSet name and new Application names.
- The duplicate name check covers one run. It cannot see an ApplicationSet that another source creates.
- Application names include the cluster name. Two clusters that match the selector get one Application each for every app.
- A render failure in one chart stops the whole run. The groups after it are not written.
- Rendering needs `helm` on the `PATH`. Remote charts also need network access.
