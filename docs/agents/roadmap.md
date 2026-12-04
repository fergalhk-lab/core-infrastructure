# Roadmap

This page records deferred work and the trade-off behind each item. Each section says what is outstanding, why it is deferred, and the evidence. Remove a section when the work is done.

## ECR pulls on CAPI clusters

**Outstanding.** The `capi-node` image holds the `ecr-credential-provider` binary at a fixed path. See `compute/images/server/capi-node/ansible/playbook.yml`. Three parts are missing.

- The chart must write the `CredentialProviderConfig` file on each node.
- The chart must add the three kubelet arguments that use that file.
- AWS needs a public issuer, an IAM OIDC provider and a pull role for the CAPI clusters.

[flows/auth-and-identity.md](flows/auth-and-identity.md) describes the pull path of the management cluster.

**Why deferred.** The image work had to be complete before the chart work. The AWS identity is a separate change.

**Evidence.** Statement from the user, 2026-12-04.

## Evaluate `kubernetes-sigs/image-builder`

**Outstanding.** Decide whether `kubernetes-sigs/image-builder` should replace the in-repo playbook.

**Trade-off.** That project maintains the node requirements for us. It also couples the build to an external repository and gives us less control.

**Why deferred.** The in-repo playbook is small and works now.

**Evidence.** Statement from the user, 2026-12-04.

## Delete old `capi-node` snapshots

**Outstanding.** Each build on `main` saves a new snapshot. Nothing deletes the old ones.

**Why deferred.** A cluster pins one snapshot. A rule to delete old snapshots must not delete a snapshot that a cluster uses.

**Evidence.** Statement from the user, 2026-12-04.

## Delete old machine templates of CAPI clusters

**Outstanding.** Each change to `image.buildTime` creates new `HCloudMachineTemplate` and `KubeadmConfigTemplate` objects. Argo CD does not prune the old ones, because CAPI gives them an owner reference to the `Cluster`. A person deletes them by hand today. See [components/cluster-chart.md](components/cluster-chart.md).

**Why deferred.** A cleanup must not delete a template that a MachineSet still uses. Old templates do no harm until they are many.

**Evidence.** Observed after the first `capi-node` rollout of `dev-main-01`, 2026-12-04.

## A list of Hetzner projects for each image

**Outstanding.** Today each image builds in each project of `config/hetzner.yaml`. An image should be able to name its own projects.

**Why deferred.** Both images are needed in both projects now. A per-image list adds a new config shape with no current use.

**Evidence.** Design decision in the `capi-node` image specification, 2026-12-04.

## Regular rebuilds of `capi-node`

**Outstanding.** Nodes take no updates after they start. A security fix reaches a node only through a new snapshot and a chart change. A scheduled rebuild would make new snapshots on a regular basis.

**Why deferred.** A rebuild changes nothing until a person updates the chart. The schedule has no use before then.

**Evidence.** Statement from the user, 2026-12-04.

## Pin the Go toolchain and the `cloud-provider-aws` source

**Outstanding.** Both images fetch the Go toolchain and the `cloud-provider-aws` source without a checksum or a commit pin. Pin them by checksum or commit in both images.

**Why deferred.** The review of the `capi-node` image found the gap. The `k3s-instance` image had it before.

**Evidence.** Review of the `capi-node` image, 2026-12-04.

## Move `capi-node` to containerd 2.x

**Outstanding.** Kubernetes 1.35 is the last minor release that supports containerd 1.x. The next Kubernetes minor needs containerd 2.x. The containerd 2.x config format changes the `sandbox_image` and `SystemdCgroup` keys. The `capi-node` playbook edits both keys. Update the playbook before the cluster chart moves to the next Kubernetes minor.

**Why deferred.** The image uses Kubernetes 1.35 now. See `compute/images/server/capi-node/build.pkr.hcl` for the versions.

**Evidence.** Final review of the `capi-node` branch, 2026-12-04.
