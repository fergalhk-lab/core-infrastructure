---
sources:
  - legacy-deployments/
  - util/render-chart.sh
  - util/render-chart/
  - .github/workflows/render-manifests.yml
  - .github/scripts/generate-manifest-diff.sh
  - .github/actions/github-app-token/
  - cluster-bootstrap/applicationset-legacy.yaml
---

# Rendered manifests

## Purpose

Charts in `legacy-deployments/` become Kubernetes manifests in a second repository, `fergalhk-lab/k8s-deployments`. ArgoCD syncs that repository to the cluster. This flow is the only path from a chart file in this repository to a running workload.

## How it works

**Path of a change.**

1. Edit or add `legacy-deployments/{cluster}/charts/{app}.yaml`. The syntax is in [../components/render-chart.md](../components/render-chart.md).
2. Open a pull request. The `pr-diff` job posts the difference in the rendered output as a comment.
3. Merge to `main`. The `render-and-push` job renders every chart and pushes the result to `k8s-deployments`.
4. ArgoCD finds the new or changed files and syncs them to the cluster. `foundation/github/org/org.tf` creates a push webhook on `k8s-deployments` and the secret `argocd/webhook-secret`. `legacy-deployments/management/charts/argocd.yaml` reads that secret. See [../components/terraform-modules.md](../components/terraform-modules.md).

**Render and push.** The `render-and-push` job runs on `push` to the default branch and on `workflow_dispatch`.

- It gets a GitHub App token from `.github/actions/github-app-token/`. The token covers only `k8s-deployments`.
- It loops over `legacy-deployments/*/charts/*.yaml`. It runs `util/render-chart.sh` on each file.
- It writes the output to `legacy/clusters/{cluster}/{app}/manifest.yaml` in `k8s-deployments`. The cluster is the directory name. The app is the file name without `.yaml`.
- It commits as `github-actions[bot]` and pushes. It skips the commit when nothing changed.
- The commit message names the SHA of the commit in this repository.

**Pull request comment.** The `pr-diff` job runs on `pull_request`.

1. It renders all charts on `main` into `/tmp/before`.
2. It rebases the pull request branch onto `main`.
3. It renders all charts again into `/tmp/after`.
4. `.github/scripts/generate-manifest-diff.sh` compares the two trees. It writes one collapsible `diff -u` block for each changed app. It writes "No changes to rendered manifests." when nothing differs.
5. A sticky comment with the header `manifest-diff` holds the result. A new run replaces the old comment.
6. If the rebase fails, the job posts a failure message under the same header. It does not render the after tree.

**How ArgoCD finds the output.** `cluster-bootstrap/applicationset-legacy.yaml` defines an ApplicationSet named `legacy-deployments`.

- A git generator watches `legacy/clusters/*/*` in `k8s-deployments` on `HEAD`.
- Each matching directory becomes an Application named `{cluster}-{app}`.
- The destination namespace is the app directory name. The destination server is the local cluster, `https://kubernetes.default.svc`.
- The sync policy is automated with `prune` and `selfHeal`. `ServerSideApply=true` is set.
- `preserveResourcesOnDeletion` is true. Deleting an Application leaves its workloads in place.

ArgoCD reads `k8s-deployments` with the repo credentials that the ArgoCD chart creates. The chart builds them from the same GitHub App secret that the workflow action reads. See [cluster-bootstrap.md](cluster-bootstrap.md).

**Transition.** The names `legacy-deployments/` and `applicationset-legacy.yaml` exist because a selector-based layout will replace `legacy-deployments/`. That layout is not on `main`. This page describes only the legacy path.

## Relationships

- [../components/render-chart.md](../components/render-chart.md) describes the tool that renders each chart.
- [cluster-bootstrap.md](cluster-bootstrap.md) explains how the first ArgoCD install loads `applicationset-legacy.yaml`.
- [../components/capi-argocd-bootstrapper.md](../components/capi-argocd-bootstrapper.md) and [../components/cluster-chart.md](../components/cluster-chart.md) are local charts that the manifests in `legacy-deployments/` can name as their source.
- [../components/go-utilities.md](../components/go-utilities.md) covers the Go module that `render-chart.sh` calls.
- [../components/terraform-modules.md](../components/terraform-modules.md) describes `foundation/github/org`, which creates the webhook.
- [auth-and-identity.md](auth-and-identity.md) covers the AWS role that the GitHub App token action assumes.

## Intent

- Unknown. Why the repository uses the rendered manifests pattern. `legacy-deployments/README.md` states the pattern and gives no reason.
- The names `legacy-deployments/` and `applicationset-legacy.yaml` mark the layout that the selector-based layout will replace. Evidence: commits a79451e and 13fe4f8, and the design specification of 2026-11-28 (not in git).
- The legacy ApplicationSet deploys every app to the cluster that runs ArgoCD. Evidence: the design specification of 2026-11-28 (not in git). It says this does not scale to more clusters.
- Unknown. Why `preserveResourcesOnDeletion` is true. The design specification of 2026-11-28 (not in git) gives the effect and no reason.
- Unknown. Why manifests go to a second repository and not to this one.
- Unknown. Why the workflow rebases the pull request onto `main` before the "after" render.

## Gotchas

- `legacy-deployments/` is the only path that the pipeline renders on `main`. Add new charts there until the selector-based layout merges.
- `legacy-deployments/README.md` still uses the old name `deployments/` in its structure list. Its "Helm manifest syntax" heading has no content.
- The push job never deletes files. Removing a chart from `legacy-deployments/` leaves its `manifest.yaml` in `k8s-deployments`. ArgoCD keeps syncing it.
- The job renders every chart on every run. One failing chart stops the whole push.
- The workflow triggers on `.github/**`, `charts/**`, `legacy-deployments/**` and `util/render-chart**`. Other paths do not render.
- The app directory name is also the Kubernetes namespace. The chart config `name` must match the file name. See [../components/render-chart.md](../components/render-chart.md).
