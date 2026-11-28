---
sources:
  - images/server/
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

Packer builds a Hetzner snapshot that already holds k3s and its helpers. The management server boots from that snapshot. A scheduled reaper deletes build servers that a failed build leaves behind.

## How it works

**What triggers a build.** `.github/workflows/server-images.yml` runs in three cases.

- A pull request changes a file under `images/server/`.
- A push to `main` changes a file under `images/server/`.
- A person starts it by hand with `workflow_dispatch`.

The `detect-changes` job runs `.github/scripts/detect-image-changes.sh`. The script returns the image directories to build.

- On a pull request, it returns each directory below `images/server/` with a file that differs from the base branch.
- On a push, it returns each directory below `images/server/` with a file that changed between the commits before and after the push.
- On a push with an unknown before-commit, it returns every image directory.
- On a manual run, it returns every image directory.

A changed directory appears in the matrix if it still exists. It needs no `*.pkr.hcl` file. The script counts a renamed file as a change in the source directory and in the destination directory. A deleted directory is not in the matrix. An image directory is a directory under `images/server/` that holds a `*.pkr.hcl` file. Only the every-directory cases use that filter. See `images/server/` for the directories.

The `get-projects` job reads the keys of `projects` in `config/hetzner.yaml`. The `build` job runs once for each pair of directory and Hetzner project.

Pull requests build the image but do not keep it. Only a build on `main` saves the snapshot. The workflow passes `save_snapshot` as true when the ref is `refs/heads/main`. The Packer variable `save_snapshot` defaults to false.

**The build action.** `.github/actions/packer-build/` does three things.

1. It calls `.github/actions/get-hcloud-token/`. That action assumes the `github-core-infrastructure` role and reads the secret `apikeys/hetzner/<project>`. See [auth-and-identity.md](auth-and-identity.md).
2. It installs Packer and Ansible from the HashiCorp apt repository.
3. It runs `packer init .` and `packer build` in the image directory.

**What Packer builds.** The files are in `images/server/k3s-instance/`.

- `image.pkr.hcl` starts a temporary server from a stock Ubuntu image. It labels that server `type=packer-build`. It labels the snapshot `instance=k3s` and `version=<build time>`. The build time is the timestamp `YYYYMMDDhhmmss`.
- `build.pkr.hcl` holds the k3s version and the ECR credential provider version. It passes both to Ansible.
- `ansible/playbook.yml` provisions the server.

**What the playbook puts in the image.**

- It upgrades the apt packages. It installs fail2ban and an sshd config. It disables `ufw`.
- It downloads the k3s binary but does not install the service.
- It builds `ecr-credential-provider` from the `cloud-provider-aws` source with a temporary Go toolchain. It then removes the toolchain and the source.
- It copies `bootstrap-k3s.sh` and `oidc-anonymous-access.yaml` to `/root/`.

**What `bootstrap-k3s.sh` does at first start.** Terraform user data calls it with three arguments. [cluster-bootstrap.md](cluster-bootstrap.md) describes the steps from the cluster's view. In short, the script installs k3s from the baked binary and waits for the API. It then applies the OIDC manifest. It sets `INSTALL_K3S_SKIP_DOWNLOAD`, so the installer script does not download the binary.

**How Terraform selects the image.** `foundation/hetzner/management/bootstrap/_data-hetzner.tf` looks up an `hcloud_image`. The selector is `instance=k3s,version=<image_version>`. The value comes from `locals.management_k8s.image_version` in `k8s.tf`. A person copies the build time of the new snapshot into that local. A new snapshot is therefore never used until someone edits the local. The edit affects only a server that Terraform creates after it.

Only the `build` job and the `reap` job can request the OIDC token. The other jobs in both workflows cannot.

**The reaper.** `.github/workflows/reap-orphaned-build-servers.yml` runs on the schedule in the file and on demand. It runs once for each Hetzner project. It runs `go run ./util/reap-orphaned-servers` with the selector `type=packer-build` and the `-max-age` value in the file. See [../components/go-utilities.md](../components/go-utilities.md).

A server is orphaned when two conditions hold. It matches the label selector. Its age is greater than the maximum age. Age is the time since the server was created. The reaper skips younger servers. It deletes servers that carry the label that Packer puts on its build server.

## Relationships

- [cluster-bootstrap.md](cluster-bootstrap.md) uses the image and runs `bootstrap-k3s.sh`.
- [auth-and-identity.md](auth-and-identity.md) explains the role that reads the Hetzner token.
- [../components/go-utilities.md](../components/go-utilities.md) covers the reaper code and its tests.
- [../components/config.md](../components/config.md) covers `config/hetzner.yaml`. Only the two workflows read it.
- [terraform-pipeline.md](terraform-pipeline.md) applies the module that selects the image.

## Intent

- Pull requests build without saving, so a change is tested without adding snapshots. Evidence: commit 00462b6 added the `save_snapshot` variable with a description that says so.
- A manual run builds each image directory. Evidence: statement from the user, 2026-11-28.
- The workflow uses a local script and not an external action, so that a compromised action cannot change the build. Evidence: statement from the user, 2026-11-28.
- Unknown. Why the reaper exists. The commit 00462b6 ("initial") gives no reason.
- Unknown. Why the baked binary is installed at first start and not during the build.
- Unknown. Why the reaper age limit and the schedule have their values.
- Unknown. Why the Terraform selector pins a version and does not take the newest snapshot.
- Unknown. Why `config/hetzner.yaml` has an empty map for the project `management`.

## Gotchas

- A merge to `main` that changes `images/server/` creates a snapshot. Nothing uses it until someone edits `image_version` in `k8s.tf`. Even then only a new or replaced server boots from it, because the server ignores image changes. See [cluster-bootstrap.md](cluster-bootstrap.md).
- `images/server/README.md` says to run Packer by hand with a token. The pipeline is the normal route.
- The snapshot label `base` says `ubuntu-22.04`. The source image in `image.pkr.hcl` is Ubuntu 24.04. Do not trust the label.
- `get-hcloud-token` hard-codes the role ARN in the action file. The account ID is in that file.
- The playbook hard-codes the Go version for the temporary toolchain. It does not read it from `go.mod`.
- The build job matrix runs once for each Hetzner project. Adding a project to `config/hetzner.yaml` builds and saves a snapshot in it.
- A manual run on `main` saves a new snapshot in each Hetzner project.
