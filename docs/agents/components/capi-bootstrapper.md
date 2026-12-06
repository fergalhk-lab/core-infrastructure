---
sources:
  - compute/charts/capi-bootstrapper/
---

# capi-bootstrapper

## Purpose

This Helm chart deploys a controller with two jobs. It watches Cluster API kubeconfig secrets and creates ArgoCD cluster secrets from them. It also reconciles its own `Cluster` objects in `cluster-api.fergal.website/v1alpha1`. For each `Cluster` with an issuer URL, it creates an ACK `OpenIDConnectProvider`, and the ACK IAM controller creates the IAM OIDC provider. The description in `Chart.yaml` states this.

## How it works

The chart creates one Deployment with one replica, a ServiceAccount, a ClusterRole, two Roles and their bindings. Its `crds/` directory holds the `Cluster` CRD. The Go source is not in this repository. `cicd/build/container-images/locals.tf` allows workflows of `fergalhk-lab/apps` to push the image to ECR.

**Permissions.**

- A ClusterRole grants `get`, `list` and `watch` on Secrets in every namespace.
- The same ClusterRole grants read access to `Cluster` objects in `cluster-api.fergal.website`, write access to their status, and read and write access to ACK `openidconnectproviders` in `iam.services.k8s.aws`. The controller creates each ACK object in the namespace of its `Cluster`, with the `Cluster` as its controller owner. Kubernetes garbage collection deletes the ACK object with the `Cluster`, and the ACK IAM controller then deletes the IAM OIDC provider. The ACK IAM controller and its AWS rights are in [../flows/auth-and-identity.md](../flows/auth-and-identity.md).
- A Role in the ArgoCD namespace grants write access to Secrets. A comment in `role.yaml` says it manages cluster secrets. The namespace comes from the value `argoCDNamespace`.
- A Role in the release namespace lets it create events. A comment in `operator-role.yaml` says it records events in its own namespace.

**Deployment.** The container receives `--argocd-namespace`. Probes use `/healthz` and `/readyz` on the port in `templates/deployment.yaml`. The memory limit equals the memory request. The container has no CPU limit. The image comes from ECR in the platform account. The cluster pulls it with the credential provider from [../flows/auth-and-identity.md](../flows/auth-and-identity.md).

**Where it deploys.** `compute/deployments/management/capi-bootstrapper/config.yaml` names this chart as a local source. `compute/deployments/management/capi-bootstrapper/values.yaml` sets the image tag to a commit SHA. The chart default for the tag is empty.

## Relationships

- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) lists it among the charts that ArgoCD syncs on the management cluster.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) renders it through the manifest above.
- [cluster-chart.md](cluster-chart.md) describes clusters whose kubeconfig secrets it would watch.
- [render-chart.md](render-chart.md) explains the local chart source.
- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) covers the ECR pull role.

## Intent

- The chart moved here from the `apps` repository. Evidence: commit 499ec45 ("move capi-argocd-bootstrapper chart from apps repo").
- The owner renamed the service from `capi-argocd-bootstrapper` to `capi-bootstrapper`, and its label and annotation prefix to `capi-bootstrapper/`. Evidence: statement from the user, 2026-12-03.
- The user chose the ACK IAM controller to manage the IAM OIDC provider of each cluster. Evidence: statement from the user, 2026-12-06.
- Unknown. Why the ClusterRole covers all namespaces.
- Unknown. Which secrets the controller selects, and which labels other than the `capi-bootstrapper/` keys it puts on the ArgoCD secrets. The source is outside this repository.
- Unknown. Why the pod declares the `ecr-pull-token` volume. It has no `volumeMounts` entry. A comment says it is required for the ECR plugin, with a TODO for a mutating webhook.

## Gotchas

- `crds/cluster-api.fergal.website_clusters.yaml` is a copy of `capi-bootstrapper/config/crd/` in `fergalhk-lab/apps`, where `controller-gen` generates it. No check compares the two. When the CRD changes in `apps`, copy it again. `helm install` does not upgrade a CRD in `crds/`. ArgoCD renders the chart with its CRDs and applies the CRD like the other objects, so a new copy updates the CRD in the cluster.
- Sync this chart before you ship an image that reconciles `Cluster` objects. Without the CRD and the RBAC rules, the controller cannot start its watches.
- To ship a new controller version, update `image.tag` in `compute/deployments/management/capi-bootstrapper/values.yaml`. A chart change alone does nothing.
- The chart uses `.Release.Name` for the names of all objects. The manifest name `capi-bootstrapper` sets them.
- The Role for ArgoCD secrets lives in the ArgoCD namespace, not the release namespace.
- The rename does not remove the old resources. After the rename syncs, delete the namespace `capi-argocd-bootstrapper`, the ClusterRole and ClusterRoleBinding `capi-argocd-bootstrapper`, and the Role and RoleBinding `capi-argocd-bootstrapper` in `argocd`. After the old pod is gone, delete each secret in `argocd` with the label `capi-argocd-bootstrapper/managed=true`. Then restart the `capi-bootstrapper` Deployment. The new controller does not see the deletion of a secret without its own label, so only a restart or the next resync creates the secrets again.
