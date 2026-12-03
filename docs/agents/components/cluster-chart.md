---
sources:
  - charts/cluster/hetzner/
---

# Cluster chart

## Purpose

The chart in `charts/cluster/hetzner/` describes one workload cluster on Hetzner Cloud as Cluster API objects. The config `deployments/clusters/charts/dev-main-01.yaml` deploys the chart.

## How it works

The chart creates these objects. The release name prefixes all object names.

- A CAPI `Cluster` and a `HetznerCluster` with a load balancer for the control plane.
- A `KubeadmControlPlane` with its `HCloudMachineTemplate`.
- A worker `MachineDeployment` with its `KubeadmConfigTemplate` and machine template.
- A `MachineHealthCheck` and an `HCloudRemediationTemplate` for the control plane and for the workers.
- An ExternalSecret named `<release>-hetzner`. It writes a `Secret` with the same name. `hetznerSecretRef` in the `HetznerCluster` refers to that `Secret`. The ExternalSecret reads the Hetzner token from `apikeys/hetzner/<project>` in Secrets Manager. `hetznerProject` in `values.yaml` selects the project.

The Kubernetes version, the replica counts and the machine types are values. The kubeadm templates install containerd, runc and the kubelet in `preKubeadmCommands`.

The CRDs come from the CAPI providers that the `cluster-api-operator` chart installs. See [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md).

## Relationships

- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) installs the CAPI providers that this chart needs.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) renders this chart for each config in `deployments/clusters/charts/`.
- [render-chart.md](render-chart.md) explains the local source syntax that such a config uses.
- [capi-argocd-bootstrapper.md](capi-argocd-bootstrapper.md) watches the kubeconfig secrets that CAPI creates for clusters like this one.

## Intent

- The chart is not dead code. Do not delete it. Evidence: statement from the user, 2026-11-28.
- Commit b1405a1 ("chore: deploy dev cluster") added the consumer `deployments/clusters/charts/dev-main-01.yaml`.
- Two releases must be able to be in one namespace. For this reason, all object names include the release name. Evidence: statement from the user, 2026-12-03.
- Commit 7dd64f9 removed the consumer, `cluster-test.yaml`. Its message is "rm cluster" and gives no reason.
- Commit 969ddf4 created the chart and `cluster-test.yaml` together. Its subject is "deploy hetzner cluster via cluster api (#56)".
- Unknown. Why the control plane and workers use `ubuntu-24.04` and not the Packer image of [../flows/server-images.md](../flows/server-images.md).
- Unknown. Why the kubeadm templates repeat the same files and kubelet arguments.

## Gotchas

- The SSH key name in `values.yaml` must exist in the Hetzner project.
- Control plane and worker kubelet arguments differ in `max-pods`. Check both templates when you change one.
- `hcloudNetwork` is disabled and the control plane endpoint host is empty. The provider fills the host.
- The ExternalSecret needs the `aws-secrets-manager` ClusterSecretStore in the same cluster.
