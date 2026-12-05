---
sources:
  - compute/deployments/management/teleport-cluster/
  - compute/charts/teleport-cluster/
  - compute/deployments/management/teleport-config/
  - compute/charts/teleport-config/
  - security/teleport/
---

# Teleport

## Purpose

Teleport gives the owner access to the management cluster and to AWS. The owner logs in with GitHub and runs `kubectl` through Teleport. The owner also opens the AWS console and the AWS CLI through Teleport. This page covers the chart config that deploys Teleport, the chart `teleport-config` that holds its runtime configuration, and the Terraform module that creates its AWS resources.

## How it works

**Path of a connection.**

1. external-dns creates the DNS records from the annotations on the Service `teleport-cluster-public` in `compute/charts/teleport-cluster/templates/`. It creates the Teleport name and the wildcard name below it. The wildcard name serves app access names, such as `aws.teleport.fergal.website`. Both records are unproxied and point at the address of the Service, which is the management server.
2. The Hetzner firewall `teleport-ingress` admits the Teleport port. It is attached to the management server together with `cloudflare-ingress`. See `firewall_ids` in `cloud/hetzner/management/bootstrap/k8s.tf` and [firewall-sync.md](firewall-sync.md).
3. The Service `teleport-cluster-public` in `compute/charts/teleport-cluster/templates/` is a `LoadBalancer` Service. The k3s ServiceLB opens the port on the server and sends traffic to the proxy pods.
4. The Teleport proxy answers on that port in multiplex mode. One port carries the web UI, SSH and Kubernetes traffic.

The chart creates its own proxy Service. The chart template fixes that Service at port 443, and Traefik owns port 443 on the server. The config therefore sets that Service to `ClusterIP`.

**Storage.** Teleport keeps no state in a PersistentVolume. `security/teleport/` creates two DynamoDB tables and one S3 bucket. One table holds the cluster state. The other holds the audit events. The bucket holds the session recordings. The same module creates the IAM role for the service account `teleport-cluster` in the namespace `teleport`, with the `pod-role` module. See [common-terraform-modules.md](common-terraform-modules.md). `app-service-role.tf` creates a second role, for the service account `teleport-kube-agent` of the application service. Its inline policy allows `sts:AssumeRole` on the engineer roles. See [../flows/auth-and-identity.md](../flows/auth-and-identity.md).

Only the auth pod uses AWS. The config puts the annotation `eks.amazonaws.com/role-arn` on the auth ServiceAccount, below `auth.annotations.serviceAccount`. The proxy ServiceAccount has no annotation. The pod identity webhook adds the credentials and the AWS region variables to the auth pod, because the values file sets no region. The pattern is the same as in [../flows/auth-and-identity.md](../flows/auth-and-identity.md).

**Certificate.** cert-manager issues the certificate. The Issuer `letsencrypt` in `compute/charts/teleport-cluster/templates/` uses the ACME DNS-01 solver with Cloudflare. An ExternalSecret reads the Cloudflare token from `apikeys/cloudflare/main`. The chart asks for the cluster name and the wildcard name below it. A wildcard name needs DNS-01.

**Login.** The chart operator is on. It reads the custom resources that the `teleport-config` chart deploys to the same namespace. It writes them to Teleport.

- `TeleportGithubConnector` `github` sends the user to the GitHub OAuth app. The connector maps the GitHub team `admins` of the organization to five roles. Terraform creates the team in `cicd/scm/github/org/teams.tf`.
- `TeleportRoleV7` `kube-admin` gives the Kubernetes group `system:masters` on all clusters that Teleport knows.
- An ExternalSecret reads the OAuth client secret from `apikeys/github-oauth/teleport`. The annotation `resources.teleport.dev/allow-lookup-from-cr` lets the connector read the Secret.
- The chart sets `localAuth: false`, so GitHub is the only way to log in.

**AWS access.** The `teleport-config` chart has the upstream chart `teleport-kube-agent` as a subchart. Its values are below the key `teleport-kube-agent` in `compute/deployments/management/teleport-config/values.yaml`. The agent runs only the application service.

- The agent joins with the `kubernetes` join method, type `in_cluster`. The `TeleportProvisionToken` `app-service` in `compute/charts/teleport-config/templates/provision-token.yaml` allows the service account `teleport:teleport-kube-agent`. The auth service checks the token with the Kubernetes API. The `teleport-cluster` chart gives the auth service account `system:auth-delegator` for this.
- The agent serves the app `aws` with the label `cloud: aws`.
- The agent gets its AWS role through the annotation on its ServiceAccount, as the auth pod does. The webhook also sets its AWS region variables. It assumes `engineer-admin` or `engineer-readonly`. See [../flows/auth-and-identity.md](../flows/auth-and-identity.md).
- The `TeleportRoleV7` `aws-access` allows apps with `cloud: aws` and lists the two engineer role ARNs. The connector gives it to the team `admins`.

**Manual steps.** Two steps are not in code.

1. Create the GitHub OAuth app. Its callback URL is in the connector in `compute/charts/teleport-config/templates/github-connector.yaml`. The connector holds the client ID, which is not a secret.
2. Put the secret `apikeys/github-oauth/teleport` in AWS Secrets Manager. The property is `client_secret`.

## Relationships

- [terraform-modules.md](terraform-modules.md) describes `security/teleport` and its order of apply.
- [firewall-sync.md](firewall-sync.md) describes the firewall `teleport-ingress`.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) covers the external-dns config in `compute/deployments/management/external-dns/`, which creates the DNS records.
- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) describes the role pattern and the readers of `apikeys/`.
- [namespaces-chart.md](namespaces-chart.md) creates the namespace `teleport`.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) explains how the config reaches the cluster.
- [render-deployments.md](render-deployments.md) describes the sync retry of the generated ApplicationSets.

## Intent

- Teleport uses raw TCP and has no Cloudflare proxy, because `kubectl` must work directly. Evidence: statement from the user, 2026-12-03.
- Teleport has a dedicated port, because the `cloudflare-ingress` firewall limits port 443 to Cloudflare and a Hetzner Load Balancer costs too much. Evidence: statement from the user, 2026-12-03.
- external-dns creates the Teleport records, not Terraform. This keeps the config in Kubernetes and not spread across Terraform and Kubernetes, which makes a migration easier. Evidence: statement from the user, 2026-12-05.
- The wildcard record serves Teleport app access names, such as `aws.teleport.fergal.website`. Evidence: statement from the user, 2026-12-05.
- Teleport uses DynamoDB and S3 and no PersistentVolume. Evidence: statement from the user, 2026-12-03.
- Terraform owns the AWS resources. Evidence: statement from the user, 2026-12-03.
- The runtime configuration is in a separate chart with literal templates, to keep it simple. Evidence: statement from the user, 2026-12-03. The chart has values only for the `teleport-kube-agent` subchart. Evidence: statement from the user, 2026-12-04.
- One agent serves all apps. A release for each agent was too much work at this stage. Evidence: statement from the user, 2026-12-04.
- The agent joins with the `kubernetes` join method, so no static join token exists. Evidence: design specification of 2026-12-04 (not in git).
- GitHub login is limited to the team `admins`. Evidence: statement from the user, 2026-12-03.
- cert-manager issues the certificate, because the built-in ACME client keeps the certificate in the data directory, and the chart gives the proxy pod an `emptyDir` for that directory. Evidence: design specification of 2026-12-03 (not in git), a call by the designer.
- The validation Jobs are off, because ArgoCD runs them as hooks before each sync and a failed hook stops the sync. Evidence: final review of 2026-12-03, a call by the designer, not a decision by the owner.

## Gotchas

- The role ARN in the ServiceAccount annotation in `compute/deployments/management/teleport-cluster/values.yaml` is a literal. It follows the default name of `pod-role`. Change it with the namespace, the service account or the cluster short name.
- `clusterName` cannot change after the first start.
- The external-dns config sets `--cloudflare-proxied` for all records. The annotation `external-dns.alpha.kubernetes.io/cloudflare-proxied: "false"` on `teleport-cluster-public` overrides it. Without the annotation, Cloudflare proxies the Teleport records and `kubectl` through Teleport fails.
- The hostnames are in the annotation on `teleport-cluster-public`. Change them with `clusterName` and `publicAddr`.
- external-dns writes a TXT owner record for each name. For a wildcard name, the TXT name contains `*`, and Cloudflare can reject it. The external-dns config sets `--txt-wildcard-replacement=wildcard`, so the TXT name of the wildcard record is `a-wildcard.teleport.fergal.website`. Evidence: `registry/txt.go` of external-dns v0.20.0.
- external-dns does not take over a record that it does not own. A record that another tool created must be deleted before external-dns can create it.
- The GitHub OAuth app and its secret are not in Terraform.
- The port is in four places that must agree: `publicAddr`, the public Service, the firewall rule and the OAuth callback URL. The callback URL is in the `teleport-config` chart.
- The `teleport-config` Application can sync before the `teleport-cluster` Application installs the CRDs. The sync retry of the ApplicationSet covers this. See [render-deployments.md](render-deployments.md).
- `compute/deployments/management/teleport-config/config.yaml` must keep `namespace: teleport`, because the operator reads only the objects in its own namespace.
- The proxy init container `wait-auth-update` has resources that the chart template fixes, including a CPU limit. The chart has no value key for them. [../flows/rendered-manifests.md](../flows/rendered-manifests.md) records this as an accepted exception.
- The config sets `validateConfigOnDeploy` to false, so no Job validates the Teleport configuration before a rollout. A bad configuration shows as a failed rollout of the auth or proxy Deployment.
- `compute/charts/teleport-cluster/` is a wrapper chart. The upstream chart version is in `compute/charts/teleport-cluster/Chart.yaml`. The values are below the key `teleport-cluster` in `compute/deployments/management/teleport-cluster/values.yaml`.
- The cluster state table has deletion protection. A delete needs a first apply that turns the protection off.
- The `teleport-kube-agent` chart names its objects from the release name, such as the StatefulSet `teleport-config` and its pod label `app`. Thus one release runs only one agent. Add a new app to the `apps` list in `compute/deployments/management/teleport-config/values.yaml`. All apps share a pod that can assume `engineer-admin`.
- The `teleport-kube-agent` version in `compute/charts/teleport-config/Chart.yaml` must equal the `teleport-cluster` version in `compute/charts/teleport-cluster/Chart.yaml`.
- Role chaining limits each AWS session to 1 hour. After 1 hour, open the app again from Teleport.
- The role ARNs in `compute/charts/teleport-config/templates/roles.yaml` and the agent role ARN in the ServiceAccount annotation in `compute/deployments/management/teleport-config/values.yaml` are literals. Change them with the Terraform that creates the roles.
- The agent chart has a `helm.sh/hook: post-delete` Job that removes the agent state. Argo CD runs this hook as a `PostDelete` hook. The ApplicationSet keeps the resources when it deletes an Application, so the Job would delete the state of a running agent, and a failed Job would block the deletion. The values set `skipHooks: true` to remove the Job.
- The values set `rbac.create: false`. The chart ClusterRole lets the agent impersonate any Kubernetes user or group, and the application service does not need it. The Role for the agent state Secret does not depend on this value.
