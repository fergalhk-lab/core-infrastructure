---
sources:
  - charts/cluster/hetzner/
---

# Cluster chart

## Purpose

The chart in `charts/cluster/hetzner/` describes one workload cluster on Hetzner Cloud as Cluster API objects. It has no consumer on `main`. The user keeps it for later use.

## How it works

The chart creates these objects. The release name prefixes most of the names.

- A CAPI `Cluster` and a `HetznerCluster` with a load balancer for the control plane.
- A `KubeadmControlPlane` with its `HCloudMachineTemplate`.
- A worker `MachineDeployment` with its `KubeadmConfigTemplate` and machine template.
- A `MachineHealthCheck` and an `HCloudRemediationTemplate` for the control plane and for the workers.
- An ExternalSecret named `hetzner`. It reads the Hetzner token from `apikeys/hetzner/<project>` in Secrets Manager. `hetznerProject` in `values.yaml` selects the project.

The Kubernetes version, the replica counts and the machine types are values. The kubeadm templates install containerd, runc and the kubelet in `preKubeadmCommands`.

The CRDs come from the CAPI providers that the `cluster-api-operator` chart installs. See [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md).

## Relationships

- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) installs the CAPI providers that this chart needs.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) would render this chart if a manifest in `legacy-deployments/` named it.
- [render-chart.md](render-chart.md) explains the local source syntax that such a manifest uses.
- [capi-argocd-bootstrapper.md](capi-argocd-bootstrapper.md) watches the kubeconfig secrets that CAPI creates for clusters like this one.

## Intent

- The chart has no consumer on `main`. The user keeps it for later use. It is not dead code. Do not delete it. Evidence: statement from the user, 2026-11-28.
- Commit 7dd64f9 removed the consumer, `cluster-test.yaml`. Its message is "rm cluster" and gives no reason.
- Commit 969ddf4 created the chart and `cluster-test.yaml` together. Its subject is "deploy hetzner cluster via cluster api (#56)".
- Unknown. Why the control plane and workers use `ubuntu-24.04` and not the Packer image of [../flows/server-images.md](../flows/server-images.md).
- Unknown. Why the kubeadm templates repeat the same files and kubelet arguments.

## Gotchas

- Nothing renders this chart on `main`. A change here has no effect until a manifest in `legacy-deployments/` names it.
- The remediation templates have fixed names. Two releases in one namespace collide.
- The SSH key name in `values.yaml` must exist in the Hetzner project.
- Control plane and worker kubelet arguments differ in `max-pods`. Check both templates when you change one.
- `hcloudNetwork` is disabled and the control plane endpoint host is empty. The provider fills the host.
- The `hetzner` ExternalSecret needs the `aws-secrets-manager` ClusterSecretStore in the same cluster.
