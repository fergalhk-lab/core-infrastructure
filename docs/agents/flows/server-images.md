---
sources:
  - compute/images/server/
  - .github/workflows/server-images.yml
  - .github/scripts/detect-image-changes.sh
  - .github/actions/packer-build/
  - .github/actions/get-hcloud-token/
  - .github/workflows/reap-orphaned-build-servers.yml
  - util/reap-orphaned-servers/
  - config/hetzner.yaml
---

# Server images

## Purpose

Packer builds two Hetzner snapshots, `k3s-instance` and `capi-node`. The `k3s-instance` snapshot already holds k3s and its helpers. The management server boots from it. The `capi-node` snapshot holds the software of a Kubernetes node. CAPI clusters boot their nodes from it. A scheduled reaper deletes build servers that a failed build leaves behind.

## How it works

**What triggers a build.** `.github/workflows/server-images.yml` runs in three cases.

- A pull request changes a file under `compute/images/server/`.
- A push to `main` changes a file under `compute/images/server/`.
- A person starts it by hand with `workflow_dispatch`.

The `detect-changes` job runs `.github/scripts/detect-image-changes.sh`. The script returns the image directories to build.

- On a pull request, it returns each directory below `compute/images/server/` with a file that differs from the base branch.
- On a push, it returns each directory below `compute/images/server/` with a file that changed between the commits before and after the push.
- On a push with an unknown before-commit, it returns every image directory.
- On a manual run, it returns every image directory.

A changed directory appears in the matrix if it still exists. It needs no `*.pkr.hcl` file. The script counts a renamed file as a change in the source directory and in the destination directory. A deleted directory is not in the matrix. An image directory is a directory under `compute/images/server/` that holds a `*.pkr.hcl` file. Only the every-directory cases use that filter. See `compute/images/server/` for the directories.

The `get-projects` job reads the keys of `projects` in `config/hetzner.yaml`. The `build` job runs once for each pair of directory and Hetzner project.

Pull requests build the image but do not keep it. Only a build on `main` saves the snapshot. The workflow passes `save_snapshot` as true when the ref is `refs/heads/main`. The Packer variable `save_snapshot` defaults to false.

**The build action.** `.github/actions/packer-build/` does three things.

1. It calls `.github/actions/get-hcloud-token/`. That action assumes the `github-core-infrastructure` role and reads the secret `apikeys/hetzner/<project>`. See [auth-and-identity.md](auth-and-identity.md).
2. It adds the HashiCorp apt repository. It installs Packer from that repository and Ansible from the Ubuntu archive.
3. It runs `packer init .` and `packer build` in the image directory.

**What Packer builds for `k3s-instance`.** The files are in `compute/images/server/k3s-instance/`.

- `image.pkr.hcl` starts a temporary server from a stock Ubuntu image. It labels that server `type=packer-build`. It labels the snapshot `instance=k3s` and `version=<build time>`. The build time is the timestamp `YYYYMMDDhhmmss`.
- `build.pkr.hcl` holds the k3s version and the ECR credential provider version. It passes both to Ansible.
- `ansible/playbook.yml` provisions the server.

**What Packer builds for `capi-node`.** The files are in `compute/images/server/capi-node/`.

- `image.pkr.hcl` starts a temporary server from a stock Ubuntu image. It labels that server `type=packer-build`. It names the snapshot `capi-node-<kubernetes version>-<build time>`. It labels the snapshot with `base`, `caph-image-name` (equal to the name), `instance=capi-node`, `kubernetes-version` and `version=<build time>`. CAPH finds the snapshot with `caph-image-name`.
- `build.pkr.hcl` holds the version locals for Kubernetes, containerd, runc, the ECR credential provider and Go. It passes them to Ansible.
- `ansible/playbook.yml` provisions the server.

The playbook puts these main items in the image. The list is not complete.

- The upgraded apt packages, the base packages, the locale, and the kernel modules and sysctl files for Cilium and Kubernetes.
- No swap entry in `fstab`.
- runc and containerd, each checked against a published checksum.
- The held `kubeadm`, `kubelet` and `kubectl` packages from the Kubernetes apt repository.
- The container images that `kubeadm` needs, pulled into containerd.
- The `ecr-credential-provider` binary at `/usr/local/lib/kubelet-credential-provider/bin/ecr-credential-provider`. The playbook builds it with a temporary Go toolchain. It then removes the toolchain and the source.
- The fail2ban config, the sshd config, `ufw disable`, the kubelet `resolv.conf` and two lines in the `.bashrc` of root. The playbook also stops kubelet.

The playbook then makes the node immutable. It masks the automatic update units. It removes the Kubernetes apt source and key.

The playbook ends with assertions. The build fails if one does not hold. They check these facts.

- The versions of `kubeadm`, `kubelet`, containerd and runc equal the pinned versions. The assertions check no other tool.
- containerd holds every image that `kubeadm` needs.
- The containerd sandbox image is the one that `kubeadm` names.
- The containerd config uses the systemd cgroup driver.
- The image has no kubelet config and no `pki` directory.
- No apt source names the Kubernetes repository.
- No automatic update unit is enabled.
- The credential provider file exists and is executable.

The playbook empties `/root/.ssh/authorized_keys` to remove the temporary Packer key. Cloud-init writes the key of the new server at first boot. The last task is `cloud-init clean` with `--machine-id`. Each new server therefore gets its own machine ID and runs cloud-init.

**How a cluster selects the `capi-node` image.** The cluster chart composes `caph-image-name` from `kubernetes.version` and `image.buildTime`. The chart gives that name to CAPH as the image name. A new snapshot is never used until a person updates `image.buildTime`.

**What the `k3s-instance` playbook puts in the image.**

- It upgrades the apt packages. It installs fail2ban and an sshd config. It disables `ufw`.
- It downloads the k3s binary but does not install the service.
- It builds `ecr-credential-provider` from the `cloud-provider-aws` source with a temporary Go toolchain. It then removes the toolchain and the source.
- It copies `bootstrap-k3s.sh` to `/root/`.

**What `bootstrap-k3s.sh` does at first start.** Terraform user data calls it with three arguments. [cluster-bootstrap.md](cluster-bootstrap.md) describes the steps from the cluster's view. In short, the script installs k3s from the baked binary and waits for the API. It sets `INSTALL_K3S_SKIP_DOWNLOAD`, so the installer script does not download the binary.

**How Terraform selects the `k3s-instance` image.** `cloud/hetzner/management/bootstrap/_data-hetzner.tf` looks up an `hcloud_image`. The selector is `instance=k3s,version=<image_version>`. The value comes from `locals.management_k8s.image_version` in `k8s.tf`. A person copies the build time of the new snapshot into that local. A new snapshot is therefore never used until someone edits the local. The edit affects only a server that Terraform creates after it.

Only the `build` job and the `reap` job can request the OIDC token. The other jobs in both workflows cannot.

**The reaper.** `.github/workflows/reap-orphaned-build-servers.yml` runs on the schedule in the file and on demand. It runs once for each Hetzner project. It runs `go run ./util/reap-orphaned-servers` with the selector `type=packer-build` and the `-max-age` value in the file. See [../components/go-utilities.md](../components/go-utilities.md).

A server is orphaned when two conditions hold. It matches the label selector. Its age is greater than the maximum age. Age is the time since the server was created. The reaper skips younger servers. It deletes servers that carry the label that Packer puts on its build server.

## Relationships

- [cluster-bootstrap.md](cluster-bootstrap.md) uses the image and runs `bootstrap-k3s.sh`.
- [auth-and-identity.md](auth-and-identity.md) explains the role that reads the Hetzner token.
- [../components/go-utilities.md](../components/go-utilities.md) covers the reaper code and its tests.
- [../components/config.md](../components/config.md) covers `config/hetzner.yaml`. Only the two workflows read it.
- [terraform-pipeline.md](terraform-pipeline.md) applies the module that selects the image.
- [../components/cluster-chart.md](../components/cluster-chart.md) describes the chart that selects the `capi-node` image.
- [../roadmap.md](../roadmap.md) lists the deferred work on the images.

## Intent

- Pull requests build without saving, so a change is tested without adding snapshots. Evidence: commit 00462b6 added the `save_snapshot` variable with a description that says so.
- A manual run builds each image directory. Evidence: statement from the user, 2026-11-28.
- The workflow uses a local script and not an external action, so that a compromised action cannot change the build. Evidence: statement from the user, 2026-11-28.
- Nodes of a CAPI cluster are immutable after they start. The `capi-node` image removes start-time dependencies. Evidence: statement from the user, 2026-12-04.
- Each `capi-node` build is pinned and never "latest". Evidence: statement from the user, 2026-12-04.
- Unknown. Why the reaper exists. The commit 00462b6 ("initial") gives no reason.
- Unknown. Why the baked binary is installed at first start and not during the build.
- Unknown. Why the reaper age limit and the schedule have their values.
- Unknown. Why the Terraform selector pins a version and does not take the newest snapshot.
- Unknown. Why `config/hetzner.yaml` has an empty map for each project.

## Gotchas

- A change to `k3s-instance` now also saves a snapshot in the project `apps-01`.
- Security fixes reach CAPI nodes only through a rebuild of `capi-node` and a chart change.
- A merge to `main` that changes `compute/images/server/` creates a snapshot. Nothing uses it until someone edits `image_version` in `k8s.tf`. Even then only a new or replaced server boots from it, because the server ignores image changes. See [cluster-bootstrap.md](cluster-bootstrap.md).
- `compute/images/server/README.md` says to run Packer by hand with a token. The pipeline is the normal route.
- In `k3s-instance`, the snapshot label `base` says `ubuntu-22.04`. The source image in `image.pkr.hcl` is Ubuntu 24.04. Do not trust the label.
- `get-hcloud-token` hard-codes the role ARN in the action file. The account ID is in that file.
- In `k3s-instance`, the playbook hard-codes the Go version for the temporary toolchain. It does not read it from `go.mod`.
- The build job matrix runs once for each Hetzner project. Adding a project to `config/hetzner.yaml` builds and saves a snapshot in it.
- A manual run on `main` saves a new snapshot in each Hetzner project.
