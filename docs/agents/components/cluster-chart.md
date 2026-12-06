---
sources:
  - compute/charts/cluster/hetzner/
---

# Cluster chart

## Purpose

The chart in `compute/charts/cluster/hetzner/` describes one workload cluster on Hetzner Cloud as Cluster API objects. No config deploys the chart now. Commit a82446a removed the last one, `compute/deployments/clusters/dev-main-01/`.

## How it works

The chart creates these objects. The release name prefixes the names of all CAPI and CAPH objects.

- A `Namespace` with the name of the release namespace.
- A CAPI `Cluster` and a `HetznerCluster` with a load balancer for the control plane.
- A `KubeadmControlPlane` with its `HCloudMachineTemplate`.
- A worker `MachineDeployment` with its `KubeadmConfigTemplate` and machine template.
- A `MachineHealthCheck` and an `HCloudRemediationTemplate` for the control plane and for the workers.
- An ExternalSecret named `hetzner`. It writes a `Secret` named `hetzner`. `hetznerSecretRef` in the `HetznerCluster` refers to that `Secret`. The ExternalSecret reads the Hetzner token from `apikeys/hetzner/<project>` in Secrets Manager. `hetznerProject` in `values.yaml` selects the project. A comment in `secret-hetzner.yaml` says that the `Secret` is copied into the workload cluster. The Hetzner cloud controller manager there uses this name.

The CAPI objects use API version `v1beta2`. These are the `Cluster`, the `MachineDeployment`, the two `MachineHealthCheck` objects, the `KubeadmControlPlane` and the `KubeadmConfigTemplate`. The CAPH objects use `infrastructure.cluster.x-k8s.io/v1beta1`, because the CAPH CRDs serve only `v1beta1`. These are the `HetznerCluster`, the two `HCloudMachineTemplate` objects and the two `HCloudRemediationTemplate` objects. A `v1beta2` ref to a CAPH object has `apiGroup`, `kind` and `name`, and no version. The `MachineHealthCheck` remediation ref is the exception. It keeps `apiVersion`.

The Kubernetes version, the image build time, the replica counts and the machine types are values. The machines boot from the `capi-node` snapshot. The values `image.buildTime` and `kubernetes.version` select it. The helper `hetzner-cluster.imageName` in `_helpers.tpl` composes the snapshot name. The kubeadm templates have no `files` and no `preKubeadmCommands`. The image holds the files, containerd, runc and the kubelet. See [../flows/server-images.md](../flows/server-images.md).

The names of the two `HCloudMachineTemplate` objects and of the `KubeadmConfigTemplate` end with `image.buildTime`. The `KubeadmControlPlane` and the `MachineDeployment` refer to them by these names. Each image build thus gets its own set of templates. An old MachineSet keeps the templates of its own revision.

The `KubeadmControlPlane` sets the API server arguments `service-account-issuer` and `service-account-jwks-uri` from the value `oidcIssuer.hostname`. The issuer is `https://<hostname>`. The JWKS URI is `https://<hostname>/openid/v1/jwks`. The value is required, and `values.yaml` has no default. The render fails when the value is missing.

The CRDs come from the CAPI providers that the `cluster-api-operator` chart installs. See [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md).

## Relationships

- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) installs the CAPI providers that this chart needs.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) renders this chart for each directory `compute/deployments/clusters/{cluster}/`.
- [render-chart.md](render-chart.md) explains the local source syntax that such a config uses.
- [capi-bootstrapper.md](capi-bootstrapper.md) watches the kubeconfig secrets that CAPI creates for clusters like this one.

## Intent

- The chart is not dead code. Do not delete it. Evidence: statement from the user, 2026-11-28.
- Commit b1405a1 ("chore: deploy dev cluster") added the consumer `compute/deployments/clusters/dev-main-01/config.yaml`. Commit a82446a ("chore: remove cluster") removed it.
- Two releases must be able to be in one namespace. For this reason, the names of the CAPI and CAPH objects include the release name. The ExternalSecret and its `Secret` do not. See the Gotchas. Evidence: statement from the user, 2026-12-03.
- Commit 7dd64f9 removed the consumer, `cluster-test.yaml`. Its message is "rm cluster" and gives no reason.
- Commit 969ddf4 created the chart and `cluster-test.yaml` together. Its subject is "deploy hetzner cluster via cluster api (#56)".
- The CAPI objects moved from `v1beta1` to `v1beta2` to remove a persistent Argo CD diff. The `v1beta1` form and the values that the server normalizes caused the diff. Evidence: statement from the user, 2026-12-03.
- The nodes use a pinned Packer image. Node start is then fast, deterministic and independent of external repositories. Evidence: statement from the user, 2026-12-04.
- Each cluster uses a public service account issuer from `oidcIssuer.hostname`. The reason is IRSA roles in a later change. The value is required and has no default, so two releases do not share a default issuer by accident. Evidence: statement from the user, 2026-12-06.
- Unknown. Why the kubeadm templates repeat the same kubelet arguments.

## Gotchas

- The SSH key name in `values.yaml` must exist in the Hetzner project.
- A change to `oidcIssuer.hostname` replaces all control plane machines. The API server then rejects tokens with the old issuer, because the chart sets one issuer only.
- The chart does not serve the discovery documents at `oidcIssuer.hostname`. Nothing creates the DNS record, the route or the IAM OIDC provider for a workload cluster yet.
- Give `oidcIssuer.hostname` with no scheme and no path. The chart does not check the form. A value such as `https://x.example.com/` gives a wrong issuer.
- Control plane and worker kubelet arguments differ in `max-pods`. Check both templates when you change one.
- `hcloudNetwork` is disabled and the control plane endpoint host is empty. At creation, Argo CD writes `host: ""`. The provider then fills the host. Argo CD ignores this field, so a later sync does not write `""` back. See the `HetznerCluster` entry in `compute/deployments/management/argocd/values.yaml`. The ignore rule has this effect only with the sync option `RespectIgnoreDifferences=true`. For this reason, each cluster config must set `syncOptions.respectIgnoreDifferences: true`. See [render-deployments.md](render-deployments.md).
- The cluster Applications use `RespectIgnoreDifferences=true`. Thus a change to `spec.data` of the `hetzner` ExternalSecret possibly does not reach an existing cluster. A new `hetznerProject` is such a change. To apply it, delete the ExternalSecret and let Argo CD create it again. This effect is inferred from the Argo CD source and was not tested on a cluster.
- Write each value in the form that the API server returns, or Argo CD shows a diff. Durations take the normalized form, for example `3m0s` and not `180s`. The `MachineHealthCheck` timeouts are integer seconds. The `timeout` of a remediation template is a duration. `extraArgs` and `kubeletExtraArgs` are lists of `name` and `value`.
- When a machine gets no node, read `/var/log/cloud-init-output.log` on the machine to find the failed step.
- A change to `image.buildTime` creates new machine templates. It replaces all control plane machines and all worker machines. A change to `kubernetes.version` also replaces the machines, because the `version` fields change.
- A change of the Kubernetes version needs a new `capi-node` build first. That build has a new build time. Change `kubernetes.version` and `image.buildTime` together. Otherwise the snapshot name does not exist.
- Machine templates are immutable. For this reason their names carry the build time. CAPH rejects a change to the spec of an `HCloudMachineTemplate` with the message `HCloudMachineTemplate.Spec is immutable`. A server-side dry run on 2026-12-04 showed this.
- Argo CD does not delete the templates of an old build. CAPI adds an owner reference to the `Cluster` on each template. Argo CD then does not list the template as a resource of the Application, so it does not prune it. Delete old templates by hand after a rollout. First make sure that no `KubeadmControlPlane`, `MachineDeployment`, MachineSet or Machine refers to them. Observed on 2026-12-04, after the first `capi-node` rollout. See [../roadmap.md](../roadmap.md).
- `kubernetes.version` in `values.yaml` has no `v` prefix. The templates add the prefix to the `version` fields. The helper removes a leading `v` from the value.
- A change to the `KubeadmControlPlane` spec or to the `MachineDeployment` template replaces machines. Before you merge such a change, run a server-side `kubectl diff` of the rendered chart against the management cluster. Give the namespace with `-n`, because the rendered objects have no namespace.
- The ExternalSecret and its `Secret` have the fixed name `hetzner`. Two releases in one namespace collide on these objects.
- The ExternalSecret needs the `aws-secrets-manager` ClusterSecretStore in the same cluster.
