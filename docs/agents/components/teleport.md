---
sources:
  - deployments/management/teleport-cluster/
  - charts/teleport-cluster/
  - deployments/management/teleport-config/
  - charts/teleport-config/
  - security/teleport/
---

# Teleport

## Purpose

Teleport gives the owner access to the management cluster. The owner logs in with GitHub and runs `kubectl` through Teleport. This page covers the chart config that deploys Teleport, the chart `teleport-config` that holds its runtime configuration, and the Terraform module that creates its AWS resources.

## How it works

**Path of a connection.**

1. The DNS record for the Teleport name is unproxied. It points at the management server. See [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md).
2. The Hetzner firewall `teleport-ingress` admits the Teleport port. It is attached to the management server together with `cloudflare-ingress`. See `firewall_ids` in `cloud/hetzner/management/bootstrap/k8s.tf` and [firewall-sync.md](firewall-sync.md).
3. The Service `teleport-cluster-public` in `charts/teleport-cluster/templates/` is a `LoadBalancer` Service. The k3s ServiceLB opens the port on the server and sends traffic to the proxy pods.
4. The Teleport proxy answers on that port in multiplex mode. One port carries the web UI, SSH and Kubernetes traffic.

The chart creates its own proxy Service. The chart template fixes that Service at port 443, and Traefik owns port 443 on the server. The config therefore sets that Service to `ClusterIP`.

**Storage.** Teleport keeps no state in a PersistentVolume. `security/teleport/` creates two DynamoDB tables and one S3 bucket. One table holds the cluster state. The other holds the audit events. The bucket holds the session recordings. The same module creates the IAM role for the service account `teleport-cluster` in the namespace `teleport`, with the `pod-role` module. See [common-terraform-modules.md](common-terraform-modules.md). `app-service-role.tf` creates a second role, for the service account `teleport-kube-agent` of the application service. Its inline policy allows `sts:AssumeRole` on the engineer roles. See [../flows/auth-and-identity.md](../flows/auth-and-identity.md).

Only the auth pod uses AWS. The config puts `AWS_ROLE_ARN`, the token path and a projected token volume below `auth:`. The proxy pod has none of these. The pattern is the same as in [../flows/auth-and-identity.md](../flows/auth-and-identity.md).

**Certificate.** cert-manager issues the certificate. The Issuer `letsencrypt` in `charts/teleport-cluster/templates/` uses the ACME DNS-01 solver with Cloudflare. An ExternalSecret reads the Cloudflare token from `apikeys/cloudflare/main`. The chart asks for the cluster name and the wildcard name below it. A wildcard name needs DNS-01.

**Login.** The chart operator is on. It reads the custom resources that the `teleport-config` chart deploys to the same namespace. It writes them to Teleport.

- `TeleportGithubConnector` `github` sends the user to the GitHub OAuth app. The connector maps the GitHub team `admins` of the organization to four roles. Terraform creates the team in `cicd/scm/github/org/teams.tf`.
- `TeleportRoleV7` `kube-admin` gives the Kubernetes group `system:masters` on all clusters that Teleport knows.
- An ExternalSecret reads the OAuth client secret from `apikeys/github-oauth/teleport`. The annotation `resources.teleport.dev/allow-lookup-from-cr` lets the connector read the Secret.
- The chart sets `localAuth: false`, so GitHub is the only way to log in.

**Manual steps.** Two steps are not in code.

1. Create the GitHub OAuth app. Its callback URL is in the connector in `charts/teleport-config/templates/github-connector.yaml`. The connector holds the client ID, which is not a secret.
2. Put the secret `apikeys/github-oauth/teleport` in AWS Secrets Manager. The property is `client_secret`.

## Relationships

- [terraform-modules.md](terraform-modules.md) describes `security/teleport` and its order of apply.
- [firewall-sync.md](firewall-sync.md) describes the firewall `teleport-ingress`.
- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) describes the DNS record.
- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) describes the role pattern and the readers of `apikeys/`.
- [namespaces-chart.md](namespaces-chart.md) creates the namespace `teleport`.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) explains how the config reaches the cluster.
- [render-deployments.md](render-deployments.md) describes the sync retry of the generated ApplicationSets.

## Intent

- Teleport uses raw TCP and has no Cloudflare proxy, because `kubectl` must work directly. Evidence: statement from the user, 2026-12-03.
- Teleport has a dedicated port, because the `cloudflare-ingress` firewall limits port 443 to Cloudflare and a Hetzner Load Balancer costs too much. Evidence: statement from the user, 2026-12-03.
- Teleport uses DynamoDB and S3 and no PersistentVolume. Evidence: statement from the user, 2026-12-03.
- Terraform owns the AWS resources. Evidence: statement from the user, 2026-12-03.
- The runtime configuration is in a separate chart with literal templates and no values, to keep it simple. Evidence: statement from the user, 2026-12-03.
- GitHub login is limited to the team `admins`. Evidence: statement from the user, 2026-12-03.
- cert-manager issues the certificate, because the built-in ACME client keeps the certificate in the data directory, and the chart gives the proxy pod an `emptyDir` for that directory. Evidence: design specification of 2026-12-03 (not in git), a call by the designer.
- The validation Jobs are off, because ArgoCD runs them as hooks before each sync and a failed hook stops the sync. Evidence: final review of 2026-12-03, a call by the designer, not a decision by the owner.

## Gotchas

- The role ARN in `deployments/management/teleport-cluster/values.yaml` is a literal. It follows the default name of `pod-role`. Change it with the namespace, the service account or the cluster short name.
- `clusterName` cannot change after the first start.
- The GitHub OAuth app and its secret are not in Terraform.
- The port is in four places that must agree: `publicAddr`, the public Service, the firewall rule and the OAuth callback URL. The callback URL is in the `teleport-config` chart.
- The `teleport-config` Application can sync before the `teleport-cluster` Application installs the CRDs. The sync retry of the ApplicationSet covers this. See [render-deployments.md](render-deployments.md).
- `deployments/management/teleport-config/config.yaml` must keep `namespace: teleport`, because the operator reads only the objects in its own namespace.
- The proxy init container `wait-auth-update` has resources that the chart template fixes, including a CPU limit. The chart has no value key for them. [../flows/rendered-manifests.md](../flows/rendered-manifests.md) records this as an accepted exception.
- The config sets `validateConfigOnDeploy` to false, so no Job validates the Teleport configuration before a rollout. A bad configuration shows as a failed rollout of the auth or proxy Deployment.
- `charts/teleport-cluster/` is a wrapper chart. The upstream chart version is in `charts/teleport-cluster/Chart.yaml`. The values are below the key `teleport-cluster` in `deployments/management/teleport-cluster/values.yaml`.
- The cluster state table has deletion protection. A delete needs a first apply that turns the protection off.
