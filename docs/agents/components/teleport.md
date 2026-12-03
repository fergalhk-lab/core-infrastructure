---
sources:
  - deployments/management/charts/teleport-cluster.yaml
  - foundation/teleport/
---

# Teleport

## Purpose

Teleport gives the owner access to the management cluster. The owner logs in with GitHub and runs `kubectl` through Teleport. This page covers the chart config that deploys Teleport and the Terraform module that creates its AWS resources.

## How it works

**Path of a connection.**

1. The DNS record for the Teleport name is unproxied. It points at the management server. See [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md).
2. The Hetzner firewall `teleport-ingress` admits the Teleport port. See [firewall-sync.md](firewall-sync.md).
3. The Service `teleport-cluster-public` in `extraObjects` is a `LoadBalancer` Service. The k3s ServiceLB opens the port on the server and sends traffic to the proxy pods.
4. The Teleport proxy answers on that port in multiplex mode. One port carries the web UI, SSH and Kubernetes traffic.

The chart creates its own proxy Service. The chart template fixes that Service at port 443, and Traefik owns port 443 on the server. The config therefore sets that Service to `ClusterIP`.

**Storage.** Teleport keeps no state in a PersistentVolume. `foundation/teleport/` creates two DynamoDB tables and one S3 bucket. One table holds the cluster state. The other holds the audit events. The bucket holds the session recordings. The same module creates the IAM role for the service account `teleport-cluster` in the namespace `teleport`, with the `pod-role` module. See [common-tfmodules.md](common-tfmodules.md).

Only the auth pod uses AWS. The config puts `AWS_ROLE_ARN`, the token path and a projected token volume below `auth:`. The proxy pod has none of these. The pattern is the same as in [../flows/auth-and-identity.md](../flows/auth-and-identity.md).

**Certificate.** cert-manager issues the certificate. The Issuer `letsencrypt` in `extraObjects` uses the ACME DNS-01 solver with Cloudflare. An ExternalSecret reads the Cloudflare token from `apikeys/cloudflare/main`. The chart asks for the cluster name and the wildcard name below it. A wildcard name needs DNS-01.

**Login.** The chart operator is on. It reads custom resources in `extraObjects` and writes them to Teleport.

- `TeleportGithubConnector` `github` sends the user to the GitHub OAuth app. The connector maps the GitHub team `admins` of the organization to four roles. Terraform creates the team in `foundation/github/org/teams.tf`.
- `TeleportRoleV7` `kube-admin` gives the Kubernetes group `system:masters` on all clusters that Teleport knows.
- An ExternalSecret reads the OAuth client secret from `apikeys/github-oauth/teleport`. The annotation `resources.teleport.dev/allow-lookup-from-cr` lets the connector read the Secret.
- The chart sets `localAuth: false`, so GitHub is the only way to log in.

**Manual steps.** Two steps are not in code.

1. Create the GitHub OAuth app. Its callback URL is in the connector in the chart config. The connector holds the client ID, which is not a secret.
2. Put the secret `apikeys/github-oauth/teleport` in AWS Secrets Manager. The property is `client_secret`.

## Relationships

- [terraform-modules.md](terraform-modules.md) describes `foundation/teleport` and its order of apply.
- [firewall-sync.md](firewall-sync.md) describes the firewall `teleport-ingress`.
- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) describes the DNS record.
- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) describes the role pattern and the readers of `apikeys/`.
- [namespaces-chart.md](namespaces-chart.md) creates the namespace `teleport`.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) explains how the config reaches the cluster.

## Intent

- Teleport uses raw TCP and has no Cloudflare proxy, because `kubectl` must work directly. Evidence: statement from the user, 2026-12-03.
- Teleport has a dedicated port, because the `cloudflare-ingress` firewall will limit port 443 to Cloudflare and a Hetzner Load Balancer costs too much. Evidence: statement from the user, 2026-12-03.
- Teleport uses DynamoDB and S3 and no PersistentVolume. Evidence: statement from the user, 2026-12-03.
- Terraform owns the AWS resources. Evidence: statement from the user, 2026-12-03.
- GitHub login is limited to the team `admins`. Evidence: statement from the user, 2026-12-03.
- cert-manager issues the certificate, because the built-in ACME client keeps the certificate in an `emptyDir`. Evidence: code comment in `lib/service/service.go` of `gravitational/teleport`.

## Gotchas

- The role ARN in the chart config is a literal. It follows the default name of `pod-role`. Change it with the namespace, the service account or the cluster short name.
- `clusterName` cannot change after the first start.
- The GitHub OAuth app and its secret are not in Terraform.
- The port is in four places that must agree: `publicAddr`, the public Service, the firewall rule and the OAuth callback URL.
- The proxy init container `wait-auth-update` has resources that the chart template fixes, including a CPU limit. The chart has no value key for them. [../flows/rendered-manifests.md](../flows/rendered-manifests.md) records this as an accepted exception.
- The chart renders two configuration validation Jobs. The value `validateConfigOnDeploy` controls them. The Jobs have `helm.sh/hook` annotations, and the annotations stay in the rendered manifest.
- Not confirmed here: the ArgoCD documentation says that ArgoCD maps the Helm `pre-install` and `pre-upgrade` hooks to its `PreSync` phase. It also says that ArgoCD supports the Helm hook delete policies. The ArgoCD documentation also says that a failed `PreSync` hook stops the sync. Nobody checked this on this cluster.
- The `auth-test` Job has the AWS environment of the auth pod. It runs as the service account `teleport-cluster-hook`, and the IAM role does not trust that account. The Job runs `teleport configure --test`.
- Not confirmed: whether `teleport configure --test` contacts AWS. If the Job fails at the first sync for this reason, set `validateConfigOnDeploy: false`. Or make the role in `foundation/teleport/role.tf` trust the hook service account too.
