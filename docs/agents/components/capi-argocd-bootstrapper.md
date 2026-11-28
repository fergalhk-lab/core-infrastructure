---
sources:
  - charts/capi-argocd-bootstrapper/
---

# capi-argocd-bootstrapper

## Purpose

This Helm chart deploys a controller that watches Cluster API kubeconfig secrets. It creates ArgoCD cluster secrets from them. That lets ArgoCD deploy to clusters that CAPI creates. The description in `Chart.yaml` states this.

## How it works

The chart creates one Deployment with one replica, a ServiceAccount, a ClusterRole, two Roles and their bindings. The Go source is not in this repository. `foundation/build/container-images/locals.tf` allows workflows of `fergalhk-lab/apps` to push the image to ECR.

**Permissions.**

- A ClusterRole grants `get`, `list` and `watch` on Secrets in every namespace. This is how it sees kubeconfig secrets.
- A Role in the ArgoCD namespace grants write access to Secrets. A comment in `role.yaml` says it manages cluster secrets. The namespace comes from the value `argoCDNamespace`.
- A Role in the release namespace lets it create events. A comment in `operator-role.yaml` says it records events in its own namespace.

**Deployment.** The container receives `--argocd-namespace`. Probes use `/healthz` and `/readyz` on port 8081. The memory limit equals the memory request. The image comes from ECR in the platform account. The cluster pulls it with the credential provider from [../flows/auth-and-identity.md](../flows/auth-and-identity.md).

**Where it deploys.** `legacy-deployments/management/charts/capi-argocd-bootstrapper.yaml` names this chart as a local source. It sets the image tag to a commit SHA. The chart default for the tag is empty.

## Relationships

- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) lists it among the charts that ArgoCD syncs on the management cluster.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) renders it through the manifest above.
- [cluster-chart.md](cluster-chart.md) describes clusters whose kubeconfig secrets it would watch.
- [render-chart.md](render-chart.md) explains the local chart source.
- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) covers the ECR pull role.

## Intent

- The chart moved here from the `apps` repository. Evidence: commit 499ec45 ("move capi-argocd-bootstrapper chart from apps repo").
- The ClusterRole is cluster-wide so that it can read kubeconfig secrets. Evidence: none beyond the chart description. Treat the reason as Unknown.
- Unknown. Which secrets the controller selects, and which labels it puts on the ArgoCD secrets. The source is outside this repository.
- Unknown. Why the pod declares the `ecr-pull-token` volume. It has no `volumeMounts` entry. A comment says it is required for the ECR plugin, with a TODO for a mutating webhook.

## Gotchas

- To ship a new controller version, update `image.tag` in the manifest in `legacy-deployments/`. A chart change alone does nothing.
- The chart uses `.Release.Name` for the names of all objects. The manifest name `capi-argocd-bootstrapper` sets them.
- The Role for ArgoCD secrets lives in the ArgoCD namespace, not the release namespace.
