---
sources:
  - config/auth.yaml
  - common/terraform-modules/authmeta/
  - common/terraform-modules/k8s/pod-role/
  - cloud/aws/platform/bootstrap/
  - cloud/hetzner/management/bootstrap/k8s-aws-oidc.tf
  - cloud/hetzner/management/bootstrap/k8s-roles.tf
  - cloud/hetzner/management/config/
  - compute/deployments/management/external-secrets/
  - compute/charts/external-secrets/
  - compute/deployments/management/ack-iam-controller/
  - security/teleport/role.tf
  - security/teleport/app-service-role.tf
  - security/teleport/locals.tf
  - compute/charts/k3s-config/
  - compute/charts/k8s-config/templates/oidc-anonymous-access.yaml
  - compute/deployments/common-k3s/k3s-config/
---

# Auth and identity

## Purpose

This page shows which identity trusts which. Two chains reach AWS. One starts in GitHub Actions. The other starts in a pod on the management cluster. A third part reads API tokens from AWS Secrets Manager.

## How it works

**GitHub Actions to AWS.**

1. `cloud/aws/platform/bootstrap/github-actions.tf` creates the IAM OIDC provider for GitHub.
2. The same file creates the role `github-core-infrastructure`. Its trust policy accepts web identity tokens whose subject is any ref of the `core-infrastructure` repository. The audience must be `sts.amazonaws.com`.
3. The role may assume the `terraform` role in each account of `config/aws.yaml`. It may read and write the state bucket. It may read secrets under `apikeys/`.
4. `common/terraform-modules/aws/account-bootstrap/` creates the `terraform` role. It trusts the `github-core-infrastructure` role by ARN and has administrator rights. `cloud/aws/platform/bootstrap/bootstrap.tf` calls it for the platform account.
5. Each root module sets its AWS provider to assume the `terraform` role. The ARN comes from `module.meta.aws_deploy_role_arns` in `common/terraform-modules/meta/`.

**GitHub Actions in other repositories.** `cicd/build/container-images/` creates one role for each GitHub repository named in its `locals.tf`. The role name is `gh-ecr-<org>-<repo>`. It trusts the GitHub OIDC provider for that repository. It may push only to the ECR repositories that the map lists for it. It may also read image manifests in those repositories. The reason is in Gotchas.

**Pod to AWS.**

1. The k3s API server signs service account tokens with an issuer hostname. The hostname is `anonymous_issuer_endpoint` in `cloud/hetzner/management/bootstrap/k8s.tf`.
2. `bootstrap-k3s.sh` sets the issuer and the JWKS URI on the API server and turns on anonymous auth. ArgoCD applies two charts after the cluster starts. The `k8s-config` chart has a ClusterRole and a ClusterRoleBinding in `templates/oidc-anonymous-access.yaml`. They let anonymous users read the two OIDC discovery paths. The `k3s-config` chart in `compute/charts/k3s-config/` has a Traefik IngressRoute that forwards those paths on the issuer hostname to the API server. Only clusters with the label `kube-distribution: k3s` get the `k3s-config` chart. Commit 9bc0494 moved both objects out of the server image. The proxied Cloudflare record in the next step points at this ingress. Evidence: code comment in `cloud/hetzner/management/bootstrap/k8s-aws-oidc.tf`.
3. `k8s-aws-oidc.tf` creates a proxied Cloudflare record for that hostname. It waits a fixed time (`time_sleep` in the file) and creates an IAM OIDC provider. The provider has no thumbprint, because the issuer uses a Cloudflare certificate from a public CA.
4. The `common/terraform-modules/k8s/cluster` module writes the provider ARN, the issuer URL and the short cluster name to SSM parameters under `/k8s/<cluster name>/`.
5. `common/terraform-modules/k8s/pod-role` reads those parameters. It creates a role that trusts the provider. The condition names the audience `sts.amazonaws.com` and the subject `system:serviceaccount:<namespace>:<service account>`.
6. A `*` for the namespace or the service account switches the subject test to `StringLike`. A `*` namespace requires `role_name`.
7. Callers: `cloud/hetzner/management/config/roles.tf`, `cloud/hetzner/management/config/ack-iam.tf`, `security/teleport/role.tf`, `security/teleport/app-service-role.tf` and `apps/billsplit/main.tf`.

The [pod-identity-webhook chart](../components/pod-identity-webhook.md) now runs on every cluster. It adds the environment variables and the token volume to a pod whose ServiceAccount has the annotation `eks.amazonaws.com/role-arn`. All consumers below use the annotation.

The main consumer is the External Secrets Operator. `cloud/hetzner/management/config/roles.tf` creates its role. `compute/deployments/management/external-secrets/values.yaml` names that role by a literal ARN in the annotation of the controller ServiceAccount. The `aws-secrets-manager` ClusterSecretStore in `compute/charts/external-secrets/templates/` uses it. Every ExternalSecret in the cluster depends on this role.

The Teleport auth pod is a second user of the annotation. `compute/deployments/management/teleport-cluster/values.yaml` names the role of `security/teleport/role.tf` by a literal ARN in the annotation of the auth ServiceAccount. The proxy ServiceAccount has no annotation. See [../components/teleport.md](../components/teleport.md).

The ACK IAM controller lets the cluster create IAM roles, policies and OIDC providers from Kubernetes objects. `cloud/hetzner/management/config/ack-iam.tf` creates its role and the boundary policy `k8s-workload-boundary`. `compute/deployments/management/ack-iam-controller/values.yaml` names the role by a literal ARN in the annotation of its ServiceAccount, as the External Secrets chart does. IAM enforces the limit on the controller. The role may create and change roles and policies only below the path `/k8s/`. It may create or re-bound a role only when the role has the boundary as its permissions boundary. The boundary has three statements. One allows every action. One denies IAM, Organizations, Account and IAM Identity Center actions. One denies `sts:AssumeRole` on every resource. A role that trusts the account root could give administrator rights, so a role with the boundary cannot assume any role. A workload still gets its own role through `sts:AssumeRoleWithWebIdentity`, which the boundary does not deny. A role that the controller creates can therefore not change IAM or assume another role. The Kyverno policies in [../components/kyverno-policies.md](../components/kyverno-policies.md) are a convenience. They reject bad objects early. They are not the security control. See `ack-iam.tf` for the action lists.

The controller also manages IAM OIDC providers. [capi-bootstrapper](../components/capi-bootstrapper.md) creates an ACK `OpenIDConnectProvider` for each workload cluster that has an issuer URL. An OIDC provider ARN has no path, so the role may manage every OIDC provider in the account, not only those below `/k8s/`. No Kyverno policy matches `OpenIDConnectProvider` objects.

**Teleport to AWS.** Engineers open the AWS console and the AWS CLI through Teleport. The chain has two steps.

1. The Teleport application service runs in the namespace `teleport` with the service account `teleport-kube-agent`. It gets its own role, `k8s-mgmt-teleport-teleport-kube-agent`, through the annotation of its ServiceAccount, as in "Pod to AWS". `security/teleport/app-service-role.tf` creates the role.
2. It assumes `engineer-admin` or `engineer-readonly`. `common/terraform-modules/aws/account-bootstrap/` creates these two roles in each account.

The trust policy of each engineer role names the account root of `platform` as principal. The condition `ArnEquals` on `aws:PrincipalArn` limits it to the role of the application service. With the account root as principal, IAM also needs an identity policy on the caller. The role of the application service has an inline policy that allows `sts:AssumeRole` on the engineer roles. `security/teleport/locals.tf` builds their ARNs from each account in `config/aws.yaml`. See [../components/teleport.md](../components/teleport.md) for the Teleport side.

**Image pulls.** `k8s-roles.tf` creates the role `k8s-management-ecr-pull`. The kubelet credential provider requests tokens for any pod, so the subject condition accepts any service account. `bootstrap-k3s.sh` in the server image receives the role ARN as an argument. See [cluster-bootstrap.md](cluster-bootstrap.md). Before each pull, the kubelet requests a token for the ServiceAccount of the pod, with the audience `sts.amazonaws.com`. The `NodeRestriction` admission plugin rejects that request unless a volume of the pod uses the audience or RBAC grants the node this audience. The [k8s-config chart](../components/k8s-config-chart.md) grants it to all nodes. The `capi-node` image holds the provider binary, but a CAPI cluster has no wiring for it yet. See [../roadmap.md](../roadmap.md).

**API tokens.** `common/terraform-modules/authmeta/` reads secrets under `apikeys/` in Secrets Manager. It outputs the Cloudflare token, Hetzner tokens by project and GitHub App values. Each flag or project list switches one secret on. `config/auth.yaml` holds the public SSH keys. `common/terraform-modules/meta/` exposes them. Secrets under `apikeys/` also have a reader in the cluster. ExternalSecrets read `apikeys/hetzner/management`, `apikeys/hetzner/apps-01`, `apikeys/cloudflare/main`, `apikeys/github/org-argocd`, `apikeys/github-oauth/argocd` and `apikeys/github-oauth/grafana` through that store. `apikeys/cloudflare/main` has two readers, `external-dns` and the Teleport Issuer. `apikeys/github-oauth/teleport` has one reader, the ExternalSecret in the `teleport-config` chart.

## Relationships

- [../components/kyverno-policies.md](../components/kyverno-policies.md) holds the Kyverno policies for the ACK IAM objects.
- [terraform-pipeline.md](terraform-pipeline.md) uses the `github-core-infrastructure` role.
- [rendered-manifests.md](rendered-manifests.md) renders that chart config and uses the AWS role that the GitHub App token action assumes.
- [../components/capi-bootstrapper.md](../components/capi-bootstrapper.md) pulls its image with the ECR pull role.
- [cluster-bootstrap.md](cluster-bootstrap.md) starts the cluster that issues the pod tokens.
- [server-images.md](server-images.md) builds the image that holds the issuer ingress and `bootstrap-k3s.sh`.
- [../components/common-terraform-modules.md](../components/common-terraform-modules.md) describes `authmeta`, `k8s/cluster`, `k8s/pod-role` and `aws/account-bootstrap`.
- [../components/pod-identity-webhook.md](../components/pod-identity-webhook.md) adds the token wiring to pods that have the role annotation.
- [../components/teleport.md](../components/teleport.md) uses a pod role and two secrets under `apikeys/`.
- [../components/config.md](../components/config.md) describes `config/auth.yaml` and `config/aws.yaml`.
- [../components/terraform-modules.md](../components/terraform-modules.md) gives the apply order of the root modules.

## Intent

- Engineers reach AWS through Teleport, so that the owner can stop using the root user for daily work. The root user stays as the break-glass path. Evidence: statement from the user, 2026-12-04.
- The engineer roles trust the account root with an `aws:PrincipalArn` condition, not the role ARN. This removes the apply order between `security/teleport` and the platform bootstrap, and a recreate of the agent role does not break the trust. Evidence: statement from the user, 2026-12-04.
- The issuer has its own hostname. The API endpoint has no publicly signed certificate, and a Cloudflare certificate on it would break mTLS. Evidence: code comment in `cloud/hetzner/management/bootstrap/k8s-aws-oidc.tf`.
- `k8s-roles.tf` builds the OIDC provider ARN from strings. This avoids a dependency cycle through the server resource. Evidence: code comment in `cloud/hetzner/management/bootstrap/k8s-roles.tf`.
- The ACK IAM controller role has a path restriction and a permissions boundary. A compromised cluster then cannot get IAM administrator rights. Evidence: statement from the user, 2026-12-03.
- The ACK IAM controller manages the IAM OIDC provider of each workload cluster, through capi-bootstrapper. Evidence: statement from the user, 2026-12-06.
- The path for roles and policies that the controller manages is `/k8s/`. Evidence: statement from the user, 2026-12-03.
- Unknown. Why the ACK IAM controller is deployed. The user said that the reason does not change the design.
- Unknown. Why the `terraform` role has administrator rights.
- Unknown. Why one `github-core-infrastructure` role serves plan and apply.
- Unknown. Why `authmeta` declares an unused AWS provider alias named `bootstrap`.

## Gotchas

- The agent role ARN in `common/terraform-modules/aws/account-bootstrap/locals.tf` is a literal. It follows the default name of `pod-role`. Change it with the namespace, the service account or the cluster short name.
- Role chaining limits each session with an engineer role to 1 hour. The application service already has a role when it assumes the engineer role.
- The `gh-ecr-<org>-<repo>` roles need `ecr:BatchGetImage`, although they only push. The push client sends a HEAD request for the manifest before it sends the manifest. Without the action, ECR accepts the layers and then returns `403 Forbidden` on that request.
- The trust policy of `github-core-infrastructure` accepts every ref of the repository, including pull requests. A plan on a pull request from this repository can read secrets under `apikeys/` and assume `terraform`. A pull request from a fork gets no OIDC token.
- The workflows give the OIDC token only to the jobs that assume the role. The trust policy still accepts every ref of the repository. See [../conventions.md](../conventions.md) for the rule.
- The role ARN in the ServiceAccount annotation in `compute/deployments/management/external-secrets/values.yaml` is a literal. It follows the default name of `pod-role`, which uses `cluster_name_short` from `k8s-aws-oidc.tf`. If you change the short name, the namespace or the service account, you must change the ARN in that file too.
- `compute/charts/external-secrets/` is a wrapper chart. The upstream chart version is in `compute/charts/external-secrets/Chart.yaml`. The values are below the key `external-secrets` in `compute/deployments/management/external-secrets/values.yaml`.
- The pod-role module fails to plan until the bootstrap root module has applied. The SSM parameters do not exist before that.
- `cluster_name` in a `pod-role` call must match the name in the `k8s/cluster` call. Today it is `management`.
- The role name is `terraform` in three places: `common/terraform-modules/meta/aws.tf`, `account-bootstrap` and the policy in `github-actions.tf`. Change all three together.
- The secrets under `apikeys/` are not created by any Terraform in this repository. They are created outside this repository. Make sure they exist before you apply a module that needs them.
- `.github/actions/github-app-token/` reads a different secret from `authmeta`. The action reads `apikeys/github/org-argocd`. `authmeta` reads `apikeys/github/terraform-core-infrastructure`.
- The role ARN in the ServiceAccount annotation in `compute/deployments/management/teleport-cluster/values.yaml` is a literal. It follows the default name of `pod-role`, as in the External Secrets values.
- The role ARN in the ServiceAccount annotation in `compute/deployments/management/ack-iam-controller/values.yaml` and the boundary ARN in `compute/charts/kyverno-policies/` are literals. Change them with the Terraform that they name.
- The boundary policy must not move below `/k8s/`. The controller could then change the boundary.
- Any user who can create an ACK `OpenIDConnectProvider` can register any issuer in the account. That user can then create a `/k8s/` role that trusts the issuer. The boundary still applies to that role. The user may also be able to adopt an existing provider through ACK resource adoption, and then change or delete it through ACK. A `Deny` statement in `ack-iam.tf` stops this for the GitHub provider and the provider of the management cluster. It reads the ARN of the second one from the SSM parameter `/k8s/management/oidc-provider-arn`. A provider of another workload cluster has no such protection.
- The boundary stops IAM escalation only. A `/k8s/` role can still use other services. The External Secrets role can read every secret.
- The controller policy has no list action on `*`. If the controller log shows a denied action, add only that action.
- The boundary does not deny writes to the SSM parameters under `/k8s/<cluster name>/` that feed each `pod-role` trust policy. A role with the boundary could change them. The change would show in a pipeline plan.
