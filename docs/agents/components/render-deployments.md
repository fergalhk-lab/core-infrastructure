---
sources:
  - util/render-deployments/
  - compute/deployments/meta.yaml
  - compute/deployments/README.md
---

# render-deployments

## Purpose

`render-deployments` turns `compute/deployments/` into the files that ArgoCD reads from `fergalhk-lab/k8s-deployments`. For each app it writes one ApplicationSet. ArgoCD renders the Helm chart of the app itself, so the program does not run `helm`. [../../../deployments/README.md](../../../compute/deployments/README.md) documents the source layout, the `meta.yaml` fields, the `config.yaml` fields and the output layout. This page does not repeat it.

## How it works

**Entry point.** `go run ./util/render-deployments -deployments <dir> -output <dir>`. Both flags are required. Each Application reads `core-infrastructure` at `HEAD`. The constant `CoreRevision` in `appset/appset.go` holds that value. `main.go` loads `meta.yaml` and then calls `render.Group` for each group in file order. It stops at the first error.

**Group and selector model.** A group is a directory name in `compute/deployments/` and an entry in `meta.yaml`. Its `clusterSelector` is copied unchanged into each ApplicationSet of the group. The pipeline never names a cluster. Only the selector binds a group to clusters. All clusters in a group get identical manifests.

**What the loader checks.** `meta.Load` calls `Parse` and then `CheckDirs`. The rules are in `meta/meta.go`, and the README summarises them. Two details are not in the README summary:

- `CheckDirs` ignores plain files in `compute/deployments/`.
- The loader does not check the content of `clusterSelector`. A missing, empty or unknown-key selector passes. The `common` group in `meta.yaml` has an empty selector.

**Output.** `render.Group` reads the directories in `{group}/` in sorted order. A missing group directory is not an error. The program skips plain files. Each directory must hold a `config.yaml`. A directory without it is an error that names the directory. For each app, `renderApp` parses the config, checks the ApplicationSet name and builds the chart source. It then writes `appsets/{group}-{app}.yaml`. The program writes nothing else, and it writes no Namespace. A group with no app directories gets no ApplicationSet.

**Checks.** `config.ParseConfig` rejects a `config.yaml` with an unknown key, such as `values` or `extraObjects`. It rejects a directory name that differs from `name`. A local `chart.source` must resolve inside the repository root. The repository root is the working directory of the program. `go run ./util/render-deployments` works only from the repository root, so the callers run it from there. A source that leaves it fails the render with an error that names the app. The program finds `values.yaml` next to `config.yaml`. An app without it gets no `valueFiles` and no `ref: values` source, because ArgoCD fails on a value file that does not exist.

**The duplicate name check.** Two different pairs of group and app can give the same name `{group}-{app}`. For example, group `a-b` with app `c` and group `a` with app `b-c` both give `a-b-c`. `main.go` makes one `seen` map for the whole run and passes it to each `render.Group` call. The map holds each ApplicationSet name and the `group/app` that produced it. `renderApp` checks the map after it parses the config and before it builds the chart source. On a clash it returns an error that names the ApplicationSet name and both sources.

**The ApplicationSet.** `appset/appset.go` builds a Go map and marshals it. It does not use a text template, because the output holds `{{ }}` strings of its own.

- The name is `{group}-{app}`, in the `argocd` namespace.
- The only generator is `clusters`. It applies the group selector. There is no `git` generator.
- Each matched cluster becomes an Application named `{group}-{cluster}-{app}`. The Application has `sources`. The destination namespace is a fixed string that the program writes at render time. The destination server is the server of the cluster.
- The first source is the chart. A remote chart uses `repoURL`, `chart` and `targetRevision` from `chart.source`, `chart.name` and `chart.version`. An OCI `repoURL` has no `oci://` scheme and no trailing slash. A local chart uses the `RepoURL` of `core-infrastructure`, its path relative to the repository root and `HEAD` as `targetRevision`. `helm.releaseName` is the app name, so the names of the resources stay the same. `helm.valueFiles` is `$values/compute/deployments/{group}/{app}/values.yaml` when the app has a `values.yaml`.
- The second source has `ref: values`. It points at `core-infrastructure` at `HEAD`. The program adds it only when the app has a `values.yaml`.
- The sync policy is automated with `prune` and `selfHeal`, and has the sync option `ServerSideApply=true`. The program adds `RespectIgnoreDifferences=true` only when the chart config sets `syncOptions.respectIgnoreDifferences: true`. With this option, a sync keeps the live value of each field that an `ignoreDifferences` rule names. For an array path, the sync keeps the complete live array. The `HetznerCluster` rule in `compute/deployments/management/argocd/values.yaml` needs the option, because the provider fills the control plane host. The option is not global. The `ExternalSecret` rule in the same file uses array paths under `.spec.data`. With the option, a change to `spec.data` of an existing ExternalSecret does not reach the cluster. This effect is inferred from the Argo CD source (`normalizeTargetResources` in `controller/sync.go`). It was not tested on a cluster. The value of `prune` is `GetPrune()` of the chart config. It is true when `syncOptions.prune` is absent. It also has a retry, because an app can sync before the `namespaces` Application creates its namespace. See [namespaces-chart.md](namespaces-chart.md). The numbers are in `appset.go`. `preserveResourcesOnDeletion` is true.
- `goTemplateOptions` sets `missingkey=error`. A missing template key fails the sync of the ApplicationSet.
- `CoreRepoURL` is a constant in `appset.go`.

**Reuse of the config parser.** The `render` package uses `config.ParseConfig` from `util/render-chart/config`. The program does not call the chart renderer. See [render-chart.md](render-chart.md).

## Relationships

- [render-chart.md](render-chart.md) covers the chart config syntax that this program parses.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) runs this program in the workflow and explains how ArgoCD reads the output.
- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) explains the `cluster-type` label that the `management` group selects, and the first ArgoCD install that uses this program.
- [namespaces-chart.md](namespaces-chart.md) covers the chart that creates the namespaces that the Applications use.
- [go-utilities.md](go-utilities.md) lists the program with the other utilities.

## Intent

- A group binds to clusters by label selector, because one cluster per directory does not scale to more clusters. Evidence: selector-based deployments design specification of 2026-11-28 (not in git), and commit 486dea2.
- The pipeline renders the ApplicationSets. ArgoCD cannot create ApplicationSets from a parent ApplicationSet, because an ApplicationSet can only create Applications. Approach A also supports a full label selector with `matchExpressions`. The owner picked approach A and rejected a single matrix ApplicationSet. A later change replaced the matrix ApplicationSet of each group with one ApplicationSet for each app (see below). Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The ApplicationSet is a Go data structure and not a template. Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The specification of 2026-11-28 chose that the loader rejects an empty selector and an unlisted directory. The designer chose these. The code rejects an unlisted directory. The code does not reject an empty or missing selector, and `meta_test.go` accepts both. The reason for the difference is unknown. Evidence: selector-based deployments design specification of 2026-11-28 (not in git), `util/render-deployments/meta/meta.go` and `util/render-deployments/meta/meta_test.go`.
- Each Application reads `core-infrastructure` at `HEAD` and not at a commit SHA. The owner asked for this on 2026-12-04 and gave no reason. Evidence: statement from the user on 2026-12-04.
- The Application name pattern and `preserveResourcesOnDeletion: true` are the owner's decisions. Evidence: selector-based deployments design specification of 2026-11-28 (not in git). It gives no reason for the last one.
- The ApplicationSet name `{group}-{app}` and the flat `appsets/` directory are calls of the designer. The owner approved the design. Evidence: per-app ApplicationSets design specification of 2026-12-03 (not in git).
- The renderer once wrote each Namespace with the annotation `Prune=false`. That annotation was a migration step. It protected the Namespaces while they moved to one Application. The renderer no longer writes a Namespace. The [namespaces chart](namespaces-chart.md) now holds the protection. Evidence: shared namespaces design specification of 2026-11-28 (not in git).
- The namespace of an Application came from the path on 2026-11-28. The owner selected this. Evidence: statement from the user, 2026-11-28.
- The namespace of an Application now comes from the chart config at render time. The program writes it into the ApplicationSet of the app. Evidence: statement from the user, 2026-12-03.
- The owner moved from one ApplicationSet for each group to one ApplicationSet for each app, so that one app can have its own settings. The first such setting is `syncOptions.prune`. Evidence: statement from the user, 2026-12-03.
- The owner chose the cutover option "merge". The new ApplicationSets generate Applications with the same names as the old ones. ArgoCD replaces the Applications and the workloads stay. Evidence: statement from the user, 2026-12-03.
- The ArgoCD source shows no path that deletes a workload or a Namespace at the cutover. This holds only if no live Application has a leftover `resources-finalizer`. The source of the ArgoCD version that `compute/charts/argocd/Chart.yaml` installs (a chart that carries ArgoCD v3.3.6 at the time of writing) gave these answers. An agent read the source and did not test them against a live cluster. Evidence: research report of 2026-12-03 (not in git).
  - While the old ApplicationSet owns an Application, the new ApplicationSet cannot take it. The new ApplicationSet logs an error for that Application and does not change it. The controller sets the error condition on the new ApplicationSet. Other Applications of the new ApplicationSet are still processed. The source shows this.
  - After the old ApplicationSet and its Applications are gone, the new ApplicationSet creates them again without a manual step. The retry depends on the error backoff of the controller. This is inferred. The research did not check which generators the requeue code applies to. An ApplicationSet with only a `clusters` generator possibly has no periodic requeue. This is not checked. The deletion of an Application does not itself wake the new ApplicationSet. If an Application is missing after approximately 20 minutes, restart the `argocd-applicationset-controller` Deployment to force a reconcile.
  - The deletion of the old Applications deletes no workload and no Namespace. The template adds no `resources-finalizer`, because `preserveResourcesOnDeletion` is true. The source shows this for the template. A live Application can still carry a finalizer from before, and the research did not check it. The Kubernetes garbage collector deletes the Application objects when the old ApplicationSet goes. The garbage collector step is inferred.
  - Not checked: whether a live Application still has a `resources-finalizer` from before `preserveResourcesOnDeletion` was set. Check it with `kubectl get applications -n argocd -o json | jq '.items[] | {name:.metadata.name, f:.metadata.finalizers}'` before the cutover.
  - At the cutover, the new Applications should have the same destination and `prune` value as the old ones. The research did not check what happens if they differ.
  - The `namespaces` Application is the one exception, because its `prune` value changes from `true` to `false` in the same merge.
- `RespectIgnoreDifferences=true` is an option of each chart config and is off by default. A global option would stop changes to `spec.data` of each existing ExternalSecret, because the `ExternalSecret` ignore rule uses array paths. Evidence: final review of branch fix/hetzner-chart-v1beta2, 2026-12-03.
- ArgoCD renders each Helm chart itself, so that a later change can inject values for each cluster from the `clusters` generator. Before this change the pipeline ran `helm template` and pushed the manifests. Evidence: statement from the user, 2026-12-04.
- The ApplicationSets stay in `k8s-deployments`. The owner does not want a pipeline that pushes to the repository that it runs in. Evidence: statement from the user, 2026-12-04.
- Each Application reads `core-infrastructure` at the commit SHA that the pipeline rendered from. A deploy happens only when the pipeline pushes to `k8s-deployments`, and a revert of one commit there rolls back the chart, the values and the local charts together. Evidence: statement from the user, 2026-12-04.
- The values of an app are in a separate plain `values.yaml` file. Inline values in the ApplicationSet need an escape for `{{ }}`. Evidence: statement from the user, 2026-12-04.
- An app that has extra objects uses a wrapper chart in `compute/charts/`, with the upstream chart as a dependency. Evidence: statement from the user, 2026-12-04.
- All apps moved to the new sources in one pipeline run. A revert in `k8s-deployments` is the fallback. Evidence: statement from the user, 2026-12-04.
- The directory layout `compute/deployments/{group}/{app}/`, the rejection of `values` and `extraObjects` in `config.yaml`, and the rule that `render-chart` renders only locally are calls of the designer. Evidence: design specification of 2026-12-04 (not in git).
- Unknown. Why all clusters of a group get identical manifests. The specification says the owner will address cluster-specific configuration when it becomes necessary.

## Gotchas

- A group in `meta.yaml` with no directory, or with no charts, gets no ApplicationSet. It deploys nothing.
- Removing a group from `meta.yaml`, or removing an app, removes the ApplicationSet from the output. ArgoCD then deletes its Applications. The workloads stay.
- A rename of an app or a group gives a new ApplicationSet name and new Application names.
- The duplicate name check covers one run. It cannot see an ApplicationSet that another source creates.
- Application names include the cluster name. Two clusters that match the selector get one Application each for every app.
- A render failure in one app stops the whole run. The groups after it are not written.
- The program needs no `helm` and no network access.
- The revision is part of each ApplicationSet. Each run on `main` changes the SHA in each file.
- A leftover `charts/` directory from the old layout in a group fails the render, because it has no `config.yaml`.
