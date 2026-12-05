---
sources:
  - cloud/hetzner/management/bootstrap/
  - compute/cluster-bootstrap/
  - compute/deployments/management/argocd/
  - compute/deployments/management/cluster-api-operator/
  - compute/charts/argocd/
  - compute/charts/cluster-api-operator/
  - compute/deployments/management/capi-bootstrapper/
---

# Cluster bootstrap

## Purpose

This page follows the management cluster from nothing to a cluster that manages itself. Terraform creates one k3s server. A person installs ArgoCD by hand. ArgoCD then syncs every chart, including its own.

## How it works

**Stage 1: Terraform creates the server.** The pipeline applies `cloud/hetzner/management/bootstrap/`. See [terraform-pipeline.md](terraform-pipeline.md).

1. `network.tf` and `ssh.tf` create the Hetzner network and the SSH keys.
2. `k8s.tf` creates the server. The image is a snapshot found by the label `instance=k3s` and the version in `locals.management_k8s.image_version`. [server-images.md](server-images.md) explains how the image is built.
3. The server has the `cloudflare-ingress` and `teleport-ingress` firewalls. Public inbound traffic is permitted only on TCP 443 from Cloudflare IPs and on TCP 3080 from any IP. Egress is not restricted. See `firewall.tf` and `compute/deployments/management/firewall-sync/values.yaml`.
4. The `user_data` runs `/root/bootstrap-k3s.sh` with three arguments. They are the API hostname, the issuer hostname and the ARN of the ECR pull role.
5. The script writes the ECR credential provider config and then installs k3s. It waits for the API and does nothing more. ArgoCD later applies the charts that let AWS read the OIDC discovery endpoints. See [auth-and-identity.md](auth-and-identity.md).
6. `k8s.tf` creates no Cloudflare records. The API server name has no DNS record. external-dns creates the Teleport records. See [../components/teleport.md](../components/teleport.md). `k8s-aws-oidc.tf` creates the issuer record and the IAM OIDC provider. See [auth-and-identity.md](auth-and-identity.md).
7. `ignore_changes = [image]` on the server means a new image version does not replace the running server.

**Stage 2: manual ArgoCD install.** Nothing in the cluster exists to install ArgoCD, so a person does it. The steps are:

1. Render the ArgoCD chart.
2. Create the `argocd` namespace with `kubectl create namespace argocd`.
3. Apply the output with `kubectl apply`.
4. Apply the files in `compute/cluster-bootstrap/` with `kubectl apply`.
5. ArgoCD then syncs all apps, which includes its own chart.

Evidence: statement from the user, 2026-11-28.

The render command for step 1 is `go run ./util/render-chart -config compute/deployments/management/argocd/config.yaml`. It renders the `argocd` wrapper chart with `compute/deployments/management/argocd/values.yaml` to standard output. It needs `helm` and network access, because it runs `helm dependency build`. The output holds the `cluster-local` Secret and three ExternalSecrets from the wrapper chart. The ExternalSecrets are `argocd-github-app-creds`, `argocd-github-sso` and `argocd-github-webhook`. At stage 2, `kubectl apply` reports "no matches for kind ExternalSecret" for them. This is expected until the External Secrets operator is installed. The `repo-creds` Secret comes from `argocd-github-app-creds`, so it exists only after that install. The output does not hold the Namespace. Before the first `kubectl apply`, the person runs `kubectl create namespace argocd`. See [../components/render-chart.md](../components/render-chart.md). Evidence that a person renders the chart by hand: statement from the user, 2026-11-28. The command changed on 2026-12-04, because ArgoCD now renders the charts (design specification of 2026-12-04, not in git). Evidence for the namespace step: shared namespaces design specification of 2026-11-28 (not in git).

**Stage 3: ArgoCD takes over.**

- `compute/cluster-bootstrap/application.yaml` is an Application named `cluster-bootstrap`. It syncs the `compute/cluster-bootstrap/` directory of this repository into the `argocd` namespace. It therefore manages itself and `application-deployments.yaml`. A comment in the file says a person applies it by hand on the first build.
- `application-deployments.yaml` syncs the ApplicationSets in `k8s-deployments`. Each one is the ApplicationSet of one app. It creates one Application for each matching cluster. See [rendered-manifests.md](rendered-manifests.md).
- The `argocd` chart is one of those charts. Once synced, ArgoCD manages its own install.
- The `cluster-api-operator` chart installs the CAPI core, kubeadm and Hetzner providers. It also creates the `hetzner-token` ExternalSecret. Its template is in `compute/charts/cluster-api-operator/templates/`.
- The `capi-bootstrapper` chart runs the workload in [../components/capi-bootstrapper.md](../components/capi-bootstrapper.md).

**The `cluster-local` Secret.** The `argocd` chart adds a Secret named `cluster-local`. Its template is in `compute/charts/argocd/templates/`. It has the ArgoCD label `argocd.argoproj.io/secret-type: cluster`. It registers the local cluster under the name `management`, with the server `https://kubernetes.default.svc`. It also has the label `cluster-type: management`. The `management` group in `compute/deployments/meta.yaml` selects clusters by that label. The generated ApplicationSets of the `management` group therefore deploy the group to this Secret's cluster. See [../components/render-deployments.md](../components/render-deployments.md). Another cluster joins the group when its ArgoCD cluster Secret has the same label.

**Secrets for ArgoCD.** The chart creates ExternalSecrets for the repo credentials, the webhook secret and the GitHub login. Their templates are in `compute/charts/argocd/templates/`. They read from AWS Secrets Manager through the `aws-secrets-manager` ClusterSecretStore. That store comes from the `external-secrets` chart.

## Relationships

- [server-images.md](server-images.md) builds the image that holds `bootstrap-k3s.sh`.
- [auth-and-identity.md](auth-and-identity.md) explains the OIDC provider, the ECR pull role and the External Secrets role that the ArgoCD secrets depend on.
- [rendered-manifests.md](rendered-manifests.md) explains how charts reach `k8s-deployments`.
- [../components/render-deployments.md](../components/render-deployments.md) renders the first ArgoCD install and defines the selector that uses the `cluster-type` label.
- [../components/render-chart.md](../components/render-chart.md) describes the chart config syntax of the ArgoCD chart.
- [../components/capi-bootstrapper.md](../components/capi-bootstrapper.md) and [../components/cluster-chart.md](../components/cluster-chart.md) cover the CAPI charts.
- [../components/go-utilities.md](../components/go-utilities.md) covers the Go module that holds the render programs.
- [../components/terraform-modules.md](../components/terraform-modules.md) gives the order of the bootstrap and config root modules.

## Intent

- The first ArgoCD install is manual. Evidence: statement from the user, 2026-11-28.
- The `cluster-local` Secret and its `cluster-type` label exist so that a group selector can match the management cluster. Evidence: selector-based deployments design specification of 2026-11-28 (not in git). Commit 30e0675 added the Secret.
- The issuer has its own hostname because the API endpoint has no public certificate. Evidence: code comment in `cloud/hetzner/management/bootstrap/k8s-aws-oidc.tf`.
- Teleport uses a dedicated port because the `cloudflare-ingress` firewall limits port 443 to Cloudflare. A Hetzner Load Balancer costs too much. The rule for the port is in `cloud/hetzner/management/bootstrap/firewall.tf`. Evidence: statement from the user, 2026-12-03.
- Ports 22, 80 and 6443 are closed to the internet. Teleport is the only remote access path. Evidence: statement from the user, 2026-12-03.
- `reposerver.parallelism.limit` in `compute/deployments/management/argocd/values.yaml` limits the repo server to one manifest generation request at a time. Other repo server calls are not limited by it. Examples are app details for the UI, revision metadata and `ls-remote`. The repo server was repeatedly OOM-killed at its memory limit. The user does not want to keep raising its memory. Evidence: statement from the user, 2026-12-04.
- Unknown. Why the server ignores image changes.
- Unknown. Why the user closed ports 22, 80 and 6443.
- Unknown. Why the `cluster-bootstrap` Application sets `prune: false` while the `deployments` Application sets `prune: true`.
- Unknown. How the management cluster is rebuilt after a failure.
- Unknown. Whether the render command in the manual steps is the one the user uses now.

## Gotchas

- Inferred from the statement from the user, 2026-11-28: the `argocd` chart is the only chart that a person renders by hand. Every later change goes through the pipeline.
- ArgoCD needs the `external-secrets` chart before its ExternalSecrets resolve. Until then the repo credentials for `k8s-deployments` do not exist.
- The `compute/cluster-bootstrap/` directory holds only two files. Any new file there is synced into the `argocd` namespace.
- The server name and the issuer name are in `locals.management_k8s`. Changing them changes the user data, the DNS records and the OIDC provider.
- `compute/deployments/` is the only path that the pipeline renders on `main`. See [rendered-manifests.md](rendered-manifests.md).
- The operator creates the provider Deployments at run time. The rendered output of the chart does not contain them. The `deployment.containers` block of each provider entry in `compute/deployments/management/cluster-api-operator/values.yaml` sets their resources. The operator replaces the whole `resources` block of the container `manager` with the override. It does not merge the override with the provider defaults. Evidence: `customizeContainer` in `internal/controller/component_customizer.go` of `cluster-api-operator` v0.26.0.
- `compute/charts/argocd/` and `compute/charts/cluster-api-operator/` are wrapper charts. The upstream chart version is in the `Chart.yaml` of each wrapper. The values are below the dependency key in `values.yaml`: `argo-cd` for ArgoCD and `cluster-api-operator` for the operator. The key `global` of ArgoCD stays at the top level, because Helm passes `global` to each dependency.
- The ApplicationSets of a group use the label on the `cluster-local` Secret. Removing or renaming the label stops the `management` group from deploying.
- SSH and the API server port 6443 do not answer from the internet. The API server name (`apiserver_endpoint` in `k8s.tf`) is a name in the API server certificate and has no DNS record. If Teleport fails, use the Hetzner console or remove `firewall_ids` through the pipeline. The server has SSH keys only and no root password. The Hetzner web console therefore needs a root password reset or rescue mode first.
- `firewall-sync` fills `cloudflare-ingress`. It needs its ECR image and its `HCLOUD_TOKEN` from External Secrets. Both need AWS to read the OIDC issuer through Cloudflare on port 443. If `cloudflare-ingress` has no inbound rules while attached, port 443 is closed. AWS cannot read the issuer. `firewall-sync` cannot run to open it. Before an apply that attaches `cloudflare-ingress`, for example a rebuild, check in the Hetzner console that the firewall has the Cloudflare rules. To recover, remove `firewall_ids` through the pipeline.
- The `cluster-bootstrap` Application reads `compute/cluster-bootstrap` at `HEAD`. A person applied it by hand. Before a merge moves that directory, change `path` in `compute/cluster-bootstrap/application.yaml`. After the merge, apply that file to the management cluster again. Until then the Application reads a path that does not exist. `prune: false` stops a deletion.
- Manifest generation requests queue behind the parallelism limit. A request in the queue still uses up the controller's repo server timeout. A slow render therefore shows as `ComparisonError` with `context deadline exceeded`, not as an OOM kill. After a commit to core-infrastructure, the repo server renders the Applications one by one, so syncs take longer. The timeout and queue behaviour is inferred from upstream ArgoCD behaviour. It is not checked in this repository.
