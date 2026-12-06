---
sources:
  - compute/deployments/
  - compute/charts/external-dns/
  - compute/charts/kube-prometheus-stack/
  - .github/workflows/render-deployments.yml
  - .github/scripts/generate-deployments-diff.sh
  - .github/actions/github-app-token/
  - compute/cluster-bootstrap/application-deployments.yaml
---

# Rendered manifests

## Purpose

Each app in `compute/deployments/` becomes one ApplicationSet in a second repository, `fergalhk-lab/k8s-deployments`. ArgoCD syncs that repository to the clusters. Each Application then renders its Helm chart from this repository. This flow is the only path from a config in this repository to a running workload. [../../../deployments/README.md](../../../compute/deployments/README.md) documents the source layout and the output layout.

## How it works

**Path of a change.**

1. Edit or add `compute/deployments/{group}/{app}/config.yaml` or `values.yaml`, or edit a chart in `compute/charts/`. The syntax is in [../components/render-chart.md](../components/render-chart.md).
2. Open a pull request. The `pr-diff` job posts the difference in the ApplicationSets as a comment. The comment does not show a change of values. The diff of the pull request shows that.
3. Merge to `main`. The `render-and-push` job renders the ApplicationSets and pushes them to `k8s-deployments`.
4. ArgoCD finds the new or changed ApplicationSets. Each Application reads the chart and `values.yaml` from `core-infrastructure` at `HEAD`. ArgoCD syncs the result to the matching clusters. `cicd/scm/github/org/org.tf` creates a push webhook on `k8s-deployments` and the secret `argocd/webhook-secret`. An ExternalSecret in `compute/charts/argocd/templates/` reads that secret. See [../components/terraform-modules.md](../components/terraform-modules.md).

**Render and push.** The `render-and-push` job runs on `push` to the default branch and on `workflow_dispatch`.

- It gets a GitHub App token from `.github/actions/github-app-token/`. The token covers only `k8s-deployments`. It checks out `k8s-deployments` into a subdirectory.
- It deletes `appsets/` and `groups/` in that checkout. It then runs `go run ./util/render-deployments` with the checkout as the output. The job needs no Helm. See [../components/render-deployments.md](../components/render-deployments.md).
- The output is `appsets/{group}-{app}.yaml`. `k8s-deployments` holds nothing else.
- It stages all changes with `git add -A` and skips the commit when nothing changed. It commits as `github-actions[bot]`. The message names the SHA of this repository.
- The push retries up to five times. After a failed push it runs `git pull --rebase`.

**Pull request comment.** The `pr-diff` job runs on `pull_request`.

1. It checks out the merge commit into `after/` and the base commit into `before/`.
2. It runs the render program of each tree into its own output directory. An old "before" tree can still require the `-revision` flag. The job passes `-revision pr-diff` to the "before" tree only when that tree has the flag. It skips the "before" render when the base has no `util/render-deployments/`.
3. `.github/scripts/generate-deployments-diff.sh` compares the two trees file by file. The trees hold only ApplicationSets. It writes one collapsible block for each changed file. It stops adding blocks before the comment limit and lists the files it left out.
4. A sticky comment with the header `deployments-diff` holds the result.

There is no rebase step. If the branch conflicts with `main`, GitHub does not start the job.

**Permissions.** The `render-and-push` job can request the OIDC token, because its GitHub App token action assumes the AWS role. The `pr-diff` job cannot request it. Only `pr-diff` can write to pull requests.

**How ArgoCD finds the output.** `compute/cluster-bootstrap/application-deployments.yaml` is an Application named `deployments`.

- It syncs the `appsets` path of `k8s-deployments` into the `argocd` namespace. The sync policy is automated with `prune` and `selfHeal`.
- Each file there is the ApplicationSet of one app. The ApplicationSet matches clusters by the group selector and creates one Application for each matched cluster. A new app appears when the `deployments` Application syncs its file. See [../components/render-deployments.md](../components/render-deployments.md).
- Until the first push creates `appsets/`, this Application reports an error.

ArgoCD reads `k8s-deployments` with the repo credentials that the ArgoCD chart creates. The chart builds them from the same GitHub App secret that the workflow action reads. See [cluster-bootstrap.md](cluster-bootstrap.md).

## Relationships

- [../components/render-deployments.md](../components/render-deployments.md) is the program that the workflow runs.
- [../components/render-chart.md](../components/render-chart.md) describes the chart config syntax and the renderer library.
- [cluster-bootstrap.md](cluster-bootstrap.md) explains how the first ArgoCD install loads `application-deployments.yaml`.
- [../components/capi-bootstrapper.md](../components/capi-bootstrapper.md), [../components/cluster-chart.md](../components/cluster-chart.md), [../components/application-chart.md](../components/application-chart.md), [../components/kyverno-policies.md](../components/kyverno-policies.md) and [../components/teleport.md](../components/teleport.md) are local charts that a config in `compute/deployments/` can name as its source.
- [../components/go-utilities.md](../components/go-utilities.md) covers the Go module that holds the render programs.
- [../components/terraform-modules.md](../components/terraform-modules.md) describes `cicd/scm/github/org`, which creates the webhook.
- [auth-and-identity.md](auth-and-identity.md) covers the AWS role that the GitHub App token action assumes.

## Intent

- The pipeline no longer renders charts. It pushes only the ApplicationSets, and ArgoCD renders the charts. Evidence: statement from the user, 2026-12-04.
- `compute/deployments/` replaced the one-cluster-per-directory layout, so that a group of apps can deploy to many clusters. Evidence: commits 486dea2 and d8635f1, and the selector-based deployments design specification of 2026-11-28 (not in git).
- The pipeline deletes `appsets/` and `groups/` before it renders, so that a removed app or group disappears from the output. The deletion of `groups/` removes the old tree on the first run after the move to Helm sources (design specification of 2026-12-04, not in git). Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The workflow has its own concurrency group, because a shared group can cancel a pending run of another workflow. Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- The push retry exists because two workflows could push at almost the same time. The selector-based deployments design specification of 2026-11-28 (not in git) marks the retry as a call by the designer, not a decision by the owner. Commit d8635f1 removed the other workflow and did not edit this one.
- Unknown. Whether the retry is kept on purpose.
- The `pr-diff` job renders each tree with its own copy of the program. This covers the pull request that adds the program. Evidence: selector-based deployments design specification of 2026-11-28 (not in git).
- Unknown. Why the repository uses the rendered manifests pattern.
- Unknown. Why manifests go to a second repository and not to this one.
- Unknown. Why `preserveResourcesOnDeletion` is true. The specification gives the effect only.
- The manual cutover of commit d8635f1 is complete. The user deleted the old ApplicationSet and the `legacy/` directory in `k8s-deployments` by hand. Evidence: statement from the user, 2026-11-28.
- Each pod that `compute/deployments/` puts in a cluster must have a CPU request, a memory request and a memory limit. Evidence: statement from the user, 2026-12-03.
- The memory right-sizing of 2026-12-06 sized each container that had Prometheus data. The request puts the peak RSS over 2 days at 70% of the request. Evidence: statement from the user, 2026-12-06.
- In the same change, the request is at least the 7-day peak RSS ÷ 0.9 and at least 32Mi. A container with an OOM kill got twice its old size. Jobs, CronJobs without data and hook pods kept their old values. Evidence: memory right-sizing design specification of 2026-12-06 (not in git).
- The `flannel` init containers `install-cni-plugin` and `install-cni` are an accepted exception, because the chart has no value key for their resources. Evidence: statement from the user, 2026-12-03.
- The proxy init container `wait-auth-update` of the `teleport-cluster` chart is an accepted exception. The chart template fixes its resources, including a CPU limit, and has no value key for them. Evidence: statement from the user, 2026-12-03.
- `compute/deployments/`, `compute/charts/` and `compute/cluster-bootstrap/` are below `compute/`, which continues the layout by domain of #103. Evidence: statements from the user, 2026-12-04.

## Gotchas

- The push job deletes the output of removed charts, including the ApplicationSet of the app. The step `rm -rf` on `appsets` and `groups` and the `git add -A` stage the deletions. ArgoCD then deletes the ApplicationSet and its Applications, and `preserveResourcesOnDeletion` keeps the workloads.
- `compute/charts/external-dns/` and `compute/charts/kube-prometheus-stack/` are examples of wrapper charts. The upstream chart version is in the `Chart.yaml` of each wrapper. The values are below the dependency key in `values.yaml` of the app directory. The key is the chart name, `external-dns` or `kube-prometheus-stack`.
- Helm renders each file in `templates/` of a wrapper chart as a template. An ExternalSecret template holds `{{ }}` text for External Secrets. Escape that text, for example `"{{ "{{ .password }}" }}"`. Helm then writes the literal `{{ .password }}`. The wrappers `argocd`, `cluster-api-operator` and `kube-prometheus-stack` have examples.
- ArgoCD runs `helm dependency build` for a local wrapper chart. It must reach each dependency repository in `Chart.yaml`. If a repository is down, the Application fails to render. Running resources stay.
- The job removes only `appsets/` and `groups/`. Any other path in `k8s-deployments` stays until a person removes it.
- The job renders no charts. A bad `config.yaml` or `meta.yaml` stops the push. A chart that fails to render fails only its own Application in ArgoCD.
- The workflow triggers on its own files, `compute/charts/**`, `compute/deployments/**`, `util/render-chart/**` and `util/render-deployments/**`. Other paths do not render.
- The Kubernetes namespace is `namespace` in the chart config, or `name` if `namespace` is absent. The chart config `name` must match the name of the app directory. See [../components/render-chart.md](../components/render-chart.md).
- Each Application reads charts and values from `core-infrastructure` at `HEAD`, not from the rendered commit. ArgoCD can see a change on `main` before the `render-and-push` job finishes. A commit that adds or deletes a `values.yaml`, or moves a local chart, can make an Application fail to sync until the new ApplicationSet arrives. This effect is inferred from the design. It was not tested on a cluster.
- `k8s-deployments` does not record which `core-infrastructure` commit a cluster runs. A revert of a render commit does not roll back values or local charts.
- Application names are `{group}-{cluster}-{app}`. ApplicationSet names are `{group}-{app}`. A rename of a group or an app creates a new ApplicationSet and new Applications.
