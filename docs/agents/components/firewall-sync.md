---
sources:
  - compute/deployments/management/firewall-sync/
  - compute/charts/firewall-sync/
  - cloud/hetzner/management/bootstrap/firewall.tf
  - cloud/hetzner/apps-01/network/
---

# firewall-sync

## Purpose

Two CronJobs run in the management cluster. They keep the inbound rules of one Hetzner firewall in each project equal to the Cloudflare IP ranges on one TCP port. The values file `compute/deployments/management/firewall-sync/values.yaml` sets the port and the schedule. The program is `firewall-sync/` in `github.com/fergalhk-lab/apps`.

## How it works

Terraform creates each firewall with no rules. It ignores later changes to the rules. The `management` project has its firewall in `cloud/hetzner/management/bootstrap/firewall.tf`. The `apps-01` project has its firewall in `cloud/hetzner/apps-01/network/`.

The config uses the [application chart](application-chart.md) and its `fromSecret` source. Each CronJob has one project. Each CronJob gets `HCLOUD_TOKEN` from its own Secret. An ExternalSecret in `compute/charts/firewall-sync/templates/` creates each Secret. The ExternalSecret reads `apikeys/hetzner/<project>` from AWS Secrets Manager.

The `sync` mode makes the program the owner of all inbound rules of the firewall. A run fails and changes nothing when the firewall does not exist. A run also fails and changes nothing when the Cloudflare source fails.

## Relationships

- [application-chart.md](application-chart.md) renders the CronJobs and has the `fromSecret` source.
- [k8s-config-chart.md](k8s-config-chart.md) lets the CronJobs pull their image from ECR. The CronJobs have no AWS token volume, so the kubelet needs that RBAC to get a pull token.
- [terraform-modules.md](terraform-modules.md) describes the two root modules that create the firewalls.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) explains how the config reaches the cluster.
- [namespaces-chart.md](namespaces-chart.md) creates the namespace `firewall-sync`. The list is in `compute/deployments/common/namespaces/values.yaml`.

## Intent

- Terraform creates the firewalls. Evidence: statement from the user, 2026-12-03.
- The `management` firewall is attached to the `management-k8s` server through `firewall_ids` in `cloud/hetzner/management/bootstrap/k8s.tf`. Evidence: statement from the user, 2026-12-03.
- The `apps-01` firewall is attached to no server and has no label selector. Evidence: statement from the user, 2026-12-03.
- The CronJobs use the `application` chart with the `fromSecret` env source. Evidence: statement from the user, 2026-12-03.
- Both CronJobs have the same schedule. Evidence: statement from the user, 2026-12-03.
- Unknown. Why the firewalls must admit only Cloudflare. The user gave no reason.

## Gotchas

- Do not add a rule for another purpose to these firewalls, by hand or in Terraform. The next run removes an inbound rule that a person adds. The program keeps outbound rules. Put such a rule in a second firewall.
- When a firewall applies to a server, Hetzner drops public inbound traffic that no rule of any attached firewall permits. Attach a firewall with care.
- The CronJobs fail with "not found" until the pipeline applies both Terraform modules.
- The release pipeline of `fergalhk-lab/apps` opens a pull request from the branch `release/firewall-sync` that sets the `tag` of the `sync-management` CronJob in `compute/deployments/management/firewall-sync/values.yaml`. The other CronJobs use the same image through the YAML alias `*image`, so the change reaches all of them. If you remove the anchor or rename `sync-management`, change the release step in `config.yaml` of `apps` too.
- `compute/charts/firewall-sync/` is a wrapper chart. Its dependency is `compute/charts/application/` through `file://../application`. The values are below the key `application` in `compute/deployments/management/firewall-sync/values.yaml`. `compute/charts/firewall-sync/Chart.yaml` pins the `file://../application` dependency to the exact version in `compute/charts/application/Chart.yaml`. A version change in `compute/charts/application/Chart.yaml` needs the same change in `compute/charts/firewall-sync/Chart.yaml`. It also needs a new `Chart.lock` from `helm dependency update compute/charts/firewall-sync`. Otherwise the dependency build fails in ArgoCD and in `render-chart`.
- The CronJobs set no `concurrencyPolicy`, because the `application` chart renders none. A pod can fail to start, for example when the image tag is not in the registry or the token Secret does not exist. The pod then stays Pending and its Job does not end. Each scheduled run then adds one more Pending pod for each CronJob. Check the pods of the namespace after the first deployment and after each change of the image tag.
- The firewall `teleport-ingress` holds the rule for the Teleport port. It is in `cloud/hetzner/management/bootstrap/firewall.tf`. It is attached to the management server together with `cloudflare-ingress`. A change that removes `teleport-ingress` from `firewall_ids` makes Teleport unreachable.
- An empty `cloudflare-ingress` firewall that is attached closes port 443. `firewall-sync` then cannot get its image or token. See [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md).
