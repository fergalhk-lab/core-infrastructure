---
sources:
  - common/terraform-modules/
---

# Common Terraform modules

## Purpose

`common/terraform-modules/` holds Terraform modules that more than one root module calls. A root module reaches them with a relative `source` path. The modules have no version.

## How it works

### meta

- Purpose: exposes the values in `config/` and the Cloudflare account ID. See [config.md](config.md).
- Inputs: none.
- Called by: `cloud/aws/platform/bootstrap`, `cicd/terraform-state-backend`, `cloud/hetzner/management/bootstrap`, `cloud/hetzner/management/config`, `cloud/hetzner/apps-01/network`, `cicd/build/container-images`, `cicd/scm/github/org`, `security/teleport`, `apps/billsplit`, `edge/zones/modules/cloudflare_zone` and `authmeta`.

### authmeta

- Purpose: reads API tokens from AWS Secrets Manager and returns them as sensitive outputs.
- Inputs: `enable_cloudflare`, `enable_github` and `enabled_hetzner_projects`. Each defaults to off or empty. The module reads only the secrets that the caller enables.
- Outputs: `cloudflare_api_key`, `hetzner_keys` by project, and the three GitHub App values.
- Called by: `edge/zones`, `cicd/scm/github/org`, `cloud/hetzner/management/bootstrap` and `cloud/hetzner/apps-01/network`. Each caller passes the outputs to its provider block.
- It assumes the `terraform` role in the platform account itself, through `meta`.

### aws/account-bootstrap

- Purpose: creates the `terraform` role in an AWS account. The role trusts the `github-core-infrastructure` role and has administrator rights.
- Purpose: creates the roles `engineer-admin` (`AdministratorAccess`) and `engineer-readonly` (`ReadOnlyAccess`). Engineers assume them through Teleport. Each role trusts the account root of `platform`, with the condition that `aws:PrincipalArn` equals the role of the Teleport application service. See [../flows/auth-and-identity.md](../flows/auth-and-identity.md).
- Inputs: none.
- Called by: `cloud/aws/platform/bootstrap`.

### cloudflare_record

- Purpose: creates one Cloudflare A record in an existing zone.
- Inputs: `zone_name`, `subdomain`, `content`, and `proxied` (default true). A proxied record has a TTL of 1, which means automatic. An unproxied record has a TTL of 60.
- Output: `fqdn`.
- Called by: `cloud/hetzner/management/bootstrap`, twice. One record is for the API server. One is for the OIDC issuer.

### k8s/cluster

- Purpose: registers a cluster in SSM so that `pod-role` can find its OIDC details.
- Inputs: `cluster_name`, `cluster_name_short`, `oidc_provider_arn` and `oidc_issuer_url`.
- Called by: `cloud/hetzner/management/bootstrap`.

### k8s/pod-role

- Purpose: creates an IAM role that one Kubernetes service account can assume.
- Inputs: `cluster_name`, `namespace`, `service_account_name`, `policy_document` (optional) and `role_name` (optional).
- Outputs: `role_arn` and `role_name`.
- Called by: `cloud/hetzner/management/config` (twice) and `apps/billsplit`.
- The default role name is `k8s-<short cluster name>-<namespace>-<service account>`.
- `policy_document` must be known at plan time, because the module sets a `count` from it. A document that names an attribute of a resource that does not exist yet stops the plan with "Invalid count argument". In that case, omit the input and attach the policy with a separate `aws_iam_role_policy` on `role_name`. `cloud/hetzner/management/config/ack-iam.tf`, `apps/billsplit/main.tf` and `security/teleport/role.tf` show the form.

## Relationships

- [terraform-modules.md](terraform-modules.md) lists the root modules that call these modules.
- [config.md](config.md) describes `meta` and the files it reads.
- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) explains the trust that `account-bootstrap`, `k8s/cluster` and `k8s/pod-role` create.
- [../conventions.md](../conventions.md) gives the file naming rules that these modules follow.

## Intent

- Unknown. Why these modules sit outside the root module tree. Commit 00462b6 created them with the message "initial".
- Unknown. Why `authmeta` returns raw secrets and does not take a provider configuration from the caller.

## Gotchas

- A change to a module here does not trigger a plan. The pipeline selects modules by changed directory. Run the workflow with `workflow_dispatch` to plan every caller. See [../flows/terraform-pipeline.md](../flows/terraform-pipeline.md).
- `pod-role` requires `role_name` when `namespace` is `*`. The variable validation enforces it. Partial wildcards are not allowed.
- A `*` in `service_account_name` with a fixed namespace needs no `role_name`. The default name then has no service account part.
- `authmeta` declares an AWS provider alias named `bootstrap`. Nothing uses it.
- `cloudflare_record` always creates an A record. It cannot create other types.
