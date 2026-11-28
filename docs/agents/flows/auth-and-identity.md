---
sources:
  - config/auth.yaml
  - common/tfmodules/authmeta/
  - common/tfmodules/k8s/pod-role/
  - foundation/aws/platform/
  - foundation/hetzner/management/bootstrap/k8s-aws-oidc.tf
  - foundation/hetzner/management/bootstrap/k8s-roles.tf
  - foundation/hetzner/management/config/
---

# Auth and identity

## Purpose

This page shows which identity trusts which. Two chains reach AWS. One starts in GitHub Actions. The other starts in a pod on the management cluster. A third part reads API tokens from AWS Secrets Manager.

## How it works

**GitHub Actions to AWS.**

1. `foundation/aws/platform/github-actions.tf` creates the IAM OIDC provider for GitHub.
2. The same file creates the role `github-core-infrastructure`. Its trust policy accepts web identity tokens whose subject is any ref of the `core-infrastructure` repository. The audience must be `sts.amazonaws.com`.
3. The role may assume the `terraform` role in each account of `config/aws.yaml`. It may read and write the state bucket. It may read secrets under `apikeys/`.
4. `common/tfmodules/aws/account-bootstrap/` creates the `terraform` role. It trusts the `github-core-infrastructure` role by ARN and has administrator rights. `foundation/aws/platform/bootstrap.tf` calls it for the platform account.
5. Each root module sets its AWS provider to assume the `terraform` role. The ARN comes from `module.meta.aws_deploy_role_arns` in `common/tfmodules/meta/`.

**GitHub Actions in other repositories.** `foundation/build/container-images/` creates one role for each GitHub repository named in its `locals.tf`. The role name is `gh-ecr-<org>-<repo>`. It trusts the GitHub OIDC provider for that repository. It may push only to the ECR repositories that the map lists for it.

**Pod to AWS.**

A comment at the top of `k8s-aws-oidc.tf` says the API endpoint has no publicly signed certificate and that a Cloudflare certificate on it would break mTLS. A comment in `k8s-roles.tf` says the ARNs of the ECR role and the OIDC provider are built from strings to avoid a dependency cycle through the server.

1. The k3s API server signs service account tokens with an issuer hostname. The hostname is `anonymous_issuer_endpoint` in `foundation/hetzner/management/bootstrap/k8s.tf`.
2. `k8s-aws-oidc.tf` creates a proxied Cloudflare record for that hostname. It waits 90 seconds, reads the TLS certificate and creates an IAM OIDC provider with the certificate fingerprint.
3. The `common/tfmodules/k8s/cluster` module writes the provider ARN, the issuer URL and the short cluster name to SSM parameters under `/k8s/<cluster name>/`.
4. `common/tfmodules/k8s/pod-role` reads those parameters. It creates a role that trusts the provider. The condition names the audience `sts.amazonaws.com` and the subject `system:serviceaccount:<namespace>:<service account>`.
5. A `*` for the namespace or the service account switches the subject test to `StringLike`. A `*` namespace requires `role_name`.
6. Callers: `foundation/hetzner/management/config/roles.tf` and `apps/billsplit/main.tf`.

**Image pulls.** `k8s-roles.tf` creates the role `k8s-management-ecr-pull`. The kubelet credential provider requests tokens for any pod, so the subject condition accepts any service account. `bootstrap-k3s.sh` in the server image receives the role ARN as an argument. See [cluster-bootstrap.md](cluster-bootstrap.md).

**API tokens.** `common/tfmodules/authmeta/` reads secrets under `apikeys/` in Secrets Manager. It outputs the Cloudflare token, Hetzner tokens by project and GitHub App values. Each flag or project list switches one secret on. `config/auth.yaml` holds the public SSH keys. `common/tfmodules/meta/` exposes them.

## Relationships

- [terraform-pipeline.md](terraform-pipeline.md) uses the `github-core-infrastructure` role.
- [rendered-manifests.md](rendered-manifests.md) uses the AWS role that the GitHub App token action assumes.
- [../components/capi-argocd-bootstrapper.md](../components/capi-argocd-bootstrapper.md) pulls its image with the ECR pull role.
- [cluster-bootstrap.md](cluster-bootstrap.md) starts the cluster that issues the pod tokens.
- [server-images.md](server-images.md) builds the image that holds the issuer ingress and `bootstrap-k3s.sh`.
- [../components/common-tfmodules.md](../components/common-tfmodules.md) describes `authmeta`, `k8s/cluster`, `k8s/pod-role` and `aws/account-bootstrap`.
- [../components/config.md](../components/config.md) describes `config/auth.yaml` and `config/aws.yaml`.
- [../components/terraform-modules.md](../components/terraform-modules.md) gives the apply order of the root modules.

## Intent

- Unknown. Why the issuer has its own hostname. A comment at the top of `k8s-aws-oidc.tf` gives a reason, but commit 00462b6 ("initial") added it.
- Unknown. Why the ECR role ARN and OIDC provider ARN are built from strings. A comment in `k8s-roles.tf` gives a reason, but commit 00462b6 ("initial") added it.
- Unknown. Why the `terraform` role has administrator rights.
- Unknown. Why one `github-core-infrastructure` role serves plan and apply.
- Unknown. Why `authmeta` declares an unused AWS provider alias named `bootstrap`.

## Gotchas

- The trust policy of `github-core-infrastructure` accepts every ref of the repository, including pull requests. A plan on a pull request from this repository can read secrets under `apikeys/` and assume `terraform`. A pull request from a fork gets no OIDC token.
- The pod-role module fails to plan until the bootstrap root module has applied. The SSM parameters do not exist before that.
- `cluster_name` in a `pod-role` call must match the name in the `k8s/cluster` call. Today it is `management`.
- The role name is `terraform` in three places: `common/tfmodules/meta/aws.tf`, `account-bootstrap` and the policy in `github-actions.tf`. Change all three together.
- The secrets under `apikeys/` are not created by any Terraform in this repository. They are created outside this repository. Make sure they exist before you apply a module that needs them.
- `.github/actions/github-app-token/` reads a different secret from `authmeta`. The action reads `apikeys/github/org-argocd`. `authmeta` reads `apikeys/github/terraform-core-infrastructure`.
