---
sources:
  - cicd/
  - cloud/
  - security/
  - edge/
  - apps/
---

# Terraform root modules

## Purpose

This page lists each Terraform root module, what it owns and what it needs from the others. A root module is a directory that `config/terraform.yaml` lists. Resources are not listed. Read the code for them.

## How it works

No root module uses `terraform_remote_state`. Modules pass data to each other in two ways:

- Through AWS SSM parameters. `common/terraform-modules/k8s/cluster` writes them and `common/terraform-modules/k8s/pod-role` reads them.
- Through data sources that look up an object by name, such as an IAM OIDC provider, an S3 bucket, a Cloudflare zone or a Hetzner image.

Nothing enforces an order between modules. The "Dependency order" section below gives the order of dependency only. The pipeline runs all selected modules in parallel. See [../flows/terraform-pipeline.md](../flows/terraform-pipeline.md).

### cicd/terraform-state-backend

- Owns: the S3 bucket for Terraform state and plans, with its lifecycle rules.
- Reads: nothing by name. Its `providers.tf` assumes the `terraform` role of the platform account, which `cloud/aws/platform/bootstrap` creates.
- Needs: `cloud/aws/platform/bootstrap` for that role. `cloud/aws/platform/bootstrap` also needs this module for the state bucket.

### cloud/aws/platform/bootstrap

- Owns: the GitHub OIDC provider and the `github-core-infrastructure` role. Calls `account-bootstrap` to create the `terraform` role in the platform account.
- Reads: the state bucket, by name.
- Needs: `cicd/terraform-state-backend`.

### edge/zones

- Owns: the Cloudflare zones and their settings. `zones.tf` lists the zones and their overrides. A nested module `modules/cloudflare_zone` holds one zone.
- Reads: the Cloudflare token, through `authmeta`.

### cloud/hetzner/management/bootstrap

- Owns: the management cluster server, its network, SSH keys and DNS records. The DNS records are the API server record, the OIDC issuer record and the unproxied Teleport record. Also owns the IAM OIDC provider for the cluster, the ECR pull role and the SSM parameters for the cluster. Also owns the Hetzner firewall `cloudflare-ingress`. Terraform ignores the rules of the firewall because `firewall-sync` writes them. See [firewall-sync.md](firewall-sync.md). Also owns the Hetzner firewall `teleport-ingress`. Terraform owns its rule, which admits the Teleport port. See `firewall.tf`.
- Reads: the server image, by selector labels. The image comes from [../flows/server-images.md](../flows/server-images.md). Reads the Cloudflare zone by name, in `cloudflare_record`. Reads the Cloudflare and Hetzner tokens through `authmeta`.
- Needs: `edge/zones`, for the zone `fergal.website`.

### cloud/hetzner/management/config

- Owns: the IAM roles for pods on the management cluster. Also owns the ACK IAM controller role and the `k8s-workload-boundary` policy.
- Reads: the SSM parameters of the cluster, through `pod-role`.
- Needs: `cloud/hetzner/management/bootstrap`.

### cloud/hetzner/apps-01/network

- Owns: the Hetzner firewall `cloudflare-ingress` in the project `apps-01`. Terraform ignores the rules of the firewall because `firewall-sync` writes them. See [firewall-sync.md](firewall-sync.md).
- Reads: the Hetzner token, through `authmeta`.
- Needs: `cloud/aws/platform/bootstrap`, for the deploy role that its `providers.tf` assumes.

### cicd/build/container-images

- Owns: the ECR repositories and the roles that let GitHub workflows push to them. `locals.tf` holds the list.
- Reads: the GitHub OIDC provider, by URL.
- Needs: `cloud/aws/platform/bootstrap`.

### cicd/scm/github/org

- Owns: the GitHub repositories, their environments including `terraform-apply`, the GitHub teams and their members, the ArgoCD webhook and its secret in Secrets Manager. `teams.tf` holds the list of teams.
- Reads: the GitHub App credentials, through `authmeta`.

### apps/billsplit

- Owns: the role for the `billsplit` namespace and the S3 bucket for the app.
- Reads: the SSM parameters of the cluster, through `pod-role`.
- Needs: `cloud/hetzner/management/bootstrap`.

### security/teleport

- Owns: the DynamoDB tables and the S3 bucket for the Teleport cluster, and the IAM role for the `teleport-cluster` service account in the `teleport` namespace.
- Reads: the SSM parameters of the cluster, through `pod-role`.
- Needs: `cloud/hetzner/management/bootstrap`, for the SSM parameters.

### Dependency order

This is the order of dependency, not an enforced order. The state backend and `cloud/aws/platform/bootstrap` depend on each other, so the first apply cannot follow it strictly. Use this order for a first apply:

1. `cicd/terraform-state-backend`. See Gotchas for the first run.
2. `cloud/aws/platform/bootstrap`.
3. `edge/zones`, `cicd/build/container-images`, `cicd/scm/github/org` and `cloud/hetzner/apps-01/network`.
4. `cloud/hetzner/management/bootstrap`.
5. `cloud/hetzner/management/config`, `security/teleport` and `apps/billsplit`.

## Relationships

- [../flows/terraform-pipeline.md](../flows/terraform-pipeline.md) runs these modules.
- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) explains the roles and trust that these modules create.
- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) uses the `bootstrap` module to start the cluster.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) relies on the webhook that `cicd/scm/github/org` creates.
- [common-terraform-modules.md](common-terraform-modules.md) describes the shared modules that these modules call.
- [config.md](config.md) describes the `meta` values that these modules read.
- [../conventions.md](../conventions.md) gives the file names that each module uses.

## Intent

- `cicd/scm/github/org` has a `terraform-apply` environment with a reviewer. Evidence: commit e39ebdf.
- The `admins` team in `cicd/scm/github/org` only exists. It grants no access to a repo or an environment. Evidence: statement from the user, 2026-12-03.
- `edge/zones` sets the SSL mode of `fergal.website` to `full`. Evidence: commit d1d7d9b says to permit self-signed certificates.
- The default SSL mode for zones is `strict`. Evidence: commit 22c59b8.
- Terraform owns the Teleport tables and the bucket, in a module of their own. Evidence: statement from the user, 2026-12-03.
- The root modules are grouped by domain: `cloud/`, `security/`, `edge/` and `cicd/`. The user found the old name `foundation/` unclear, and the old tree had no logical order. Evidence: statement from the user, 2026-12-04.
- `apps/billsplit` stays at `apps/`, because it holds resources for one workload, not cloud infrastructure. Evidence: statement from the user, 2026-12-04.
- The Kubernetes parts and the server images are in the `compute/` domain. `compute/` holds `deployments/`, `charts/`, `images/` and `cluster-bootstrap/`. `util/` stays at the repository root. Evidence: statements from the user, 2026-12-04.
- Unknown. Why `bootstrap` and `config` are separate modules for the management cluster. The code shows only that `config` needs the SSM parameters from `bootstrap`.

## Gotchas

- The dependency between two modules is invisible to Terraform. A plan fails when the other module has not yet applied.
- `cicd/terraform-state-backend` stores its own state in the bucket that it creates, and `cloud/aws/platform/bootstrap` creates the role that each module assumes. The code does not show how the first run works.
- `cloud/hetzner/management/bootstrap` ignores changes to the server image. A new `image_version` in `k8s.tf` does not replace a running server.
- A new root module needs a line in `config/terraform.yaml`.
- `github_team_members` is authoritative in `cicd/scm/github/org`. Terraform removes a team member that someone adds by hand.
