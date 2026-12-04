---
sources:
  - config/
  - common/terraform-modules/meta/
---

# Config

## Purpose

`config/` holds shared values as YAML files. Terraform and GitHub workflows both read them. The `meta` module is the one way for Terraform to read the files.

## How it works

Each file has its own readers.

| File | Holds | Read by |
|---|---|---|
| `config/terraform.yaml` | `modules`: the root modules that the pipeline runs | `generate-matrix` job in `.github/workflows/terraform.yml`, with `yq` |
| `config/aws.yaml` | `accounts`: the AWS accounts, by name, each with an `id` | `common/terraform-modules/meta/aws.tf` |
| `config/auth.yaml` | `ssh_public_keys`: public keys by name | `common/terraform-modules/meta/auth.tf` |
| `config/hetzner.yaml` | `projects`: the Hetzner project names, as map keys | `.github/workflows/server-images.yml` and `.github/workflows/reap-orphaned-build-servers.yml`, with `yq` |

**The `meta` module.** A root module instantiates it in a file named `meta.tf`:

```hcl
module "meta" {
  source = "<relative path>/common/terraform-modules/meta"
}
```

The module calls `yamldecode(file(...))` on `config/aws.yaml` and `config/auth.yaml`. It reaches the files with `path.module` and `../../../config/`. The module exposes these outputs:

- `aws_account_ids`: account name to account ID.
- `aws_deploy_role_arns`: account name to the ARN of the `terraform` role in that account. The role name is a local in `aws.tf`.
- `ssh_public_keys`: key name to public key.
- `cloudflare_account_id`: a literal in `meta.tf`, not read from `config/`.

A root module then writes `module.meta.aws_deploy_role_arns["platform"]` in its AWS provider. `cloud/hetzner/management/bootstrap/ssh.tf` makes one Hetzner SSH key for each entry of `ssh_public_keys`.

## Relationships

- [../flows/terraform-pipeline.md](../flows/terraform-pipeline.md) reads `config/terraform.yaml`.
- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) uses the account IDs for role trust and uses the SSH keys.
- [../flows/server-images.md](../flows/server-images.md) reads the Hetzner project names.
- [common-terraform-modules.md](common-terraform-modules.md) lists `meta` with the other shared modules. `authmeta` instantiates `meta`.
- [terraform-modules.md](terraform-modules.md) lists the root modules that call `meta`.

## Intent

- Unknown. Why `config/` is one directory for shared values. Commit 00462b6 created it with the message "initial".
- Unknown. Why the Cloudflare account ID lives in `meta.tf` and not in a file in `config/`.

## Gotchas

- Do not copy values from these files into a page or into code. Refer to the file.
- `config/hetzner.yaml` lists the projects `management` and `apps-01`. Each server image builds in each project.
- `config/hetzner.yaml` has no Terraform reader. `authmeta` takes Hetzner project names as its own variable.
- A new AWS account needs the `terraform` role. `common/terraform-modules/aws/account-bootstrap/` creates it. The role in `cloud/aws/platform/bootstrap/github-actions.tf` may assume the `terraform` role in each account of `config/aws.yaml`.
- A new root module needs a line in `config/terraform.yaml`. See [../flows/terraform-pipeline.md](../flows/terraform-pipeline.md).
- The `meta` module finds the files by relative path from its own location. A move of `common/terraform-modules/meta/` or `config/` that changes the relative path between them breaks it.
- `config/auth.yaml` holds public keys only. Secret tokens live in Secrets Manager, read by `authmeta`.
