# Agent wiki

This wiki records what the code cannot show by itself: how the parts connect, why a part is as it is, and facts that are slow to find. Read this page first. Then read each page that covers a path you will change.

## Page format

Each page in `flows/` and `components/` starts with YAML frontmatter that lists `sources`. Each entry is a path relative to the repository root. A directory entry ends with `/` and covers all files below it. A page covers a file if one entry equals the file path or is a directory prefix of it.

After the frontmatter, each page has five sections in this order: Purpose, How it works, Relationships, Intent and Gotchas. A section with no content contains "None known.". The `AGENTS.md` file at the repository root explains how to find the pages for a file and when to update them.

## Conventions

- [conventions.md](conventions.md): the rules that apply across the repository, and the shared Terraform file names.

## Roadmap

- [roadmap.md](roadmap.md): the deferred work and the trade-off behind each item.

## Flows

A flow is a process that crosses directories.

- [flows/terraform-pipeline.md](flows/terraform-pipeline.md): how the pipeline plans and applies each Terraform root module against the shared state backend.
- [flows/rendered-manifests.md](flows/rendered-manifests.md): how charts in `compute/deployments/` are rendered and pushed to the deployment repository, and how ArgoCD finds them.
- [flows/cluster-bootstrap.md](flows/cluster-bootstrap.md): how the management cluster starts, from its Hetzner servers to ArgoCD to the CAPI charts.
- [flows/server-images.md](flows/server-images.md): how Packer builds server images, and how a reaper removes orphaned build servers.
- [flows/auth-and-identity.md](flows/auth-and-identity.md): how OIDC links GitHub Actions, AWS and the cluster.

## Components

A component is a part that has one home in the tree.

- [components/config.md](components/config.md): the YAML files in `config/` and how the `meta` module exposes them.
- [components/terraform-modules.md](components/terraform-modules.md): the root modules in `cloud/`, `security/`, `edge/`, `cicd/` and `apps/`, and their order of dependency.
- [components/firewall-sync.md](components/firewall-sync.md): the two CronJobs that keep the `cloudflare-ingress` Hetzner firewalls equal to the Cloudflare IP ranges.
- [components/common-terraform-modules.md](components/common-terraform-modules.md): the shared Terraform modules in `common/terraform-modules/`.
- [components/cluster-chart.md](components/cluster-chart.md): the Helm chart in `compute/charts/cluster/hetzner/` that describes a cluster.
- [components/capi-bootstrapper.md](components/capi-bootstrapper.md): the Helm chart in `compute/charts/capi-bootstrapper/` that watches CAPI kubeconfig secrets and creates ArgoCD cluster secrets.
- [components/kyverno-policies.md](components/kyverno-policies.md): the Helm chart in `compute/charts/kyverno-policies/` that holds all Kyverno policies, and the Kyverno deployment in `compute/deployments/common/kyverno/`.
- [components/k8s-config-chart.md](components/k8s-config-chart.md): the Helm chart in `compute/charts/k8s-config/` that holds cluster-wide config, such as the RBAC that lets kubelets request ECR pull tokens, and its config in `compute/deployments/common/k8s-config/config.yaml`.
- [components/namespaces-chart.md](components/namespaces-chart.md): the Helm chart in `compute/charts/namespaces/` that creates every Namespace, and the list in `compute/deployments/common/namespaces/values.yaml`.
- [components/pod-identity-webhook.md](components/pod-identity-webhook.md): the Helm chart in `compute/charts/pod-identity-webhook/` that installs the AWS pod identity webhook on every cluster, and its config in `compute/deployments/common/pod-identity-webhook/config.yaml`.
- [components/application-chart.md](components/application-chart.md): the Helm chart in `compute/charts/application/` that renders the output of the `deployer` tool from a `deployer` config, and its tests.
- [components/helm-unittest.md](components/helm-unittest.md): the generic BATS harness in `util/helm-unittest/` that tests each chart with a `unittest/` directory, and its workflow.
- [components/render-chart.md](components/render-chart.md): the chart config syntax in `util/render-chart/config/` and the renderer library.
- [components/render-deployments.md](components/render-deployments.md): the `util/render-deployments/` program, the group and selector model in `compute/deployments/meta.yaml`, and the generated ApplicationSets.
- [components/go-utilities.md](components/go-utilities.md): the Go module layout, the utilities under `util/`, and how to run their tests.
- [components/teleport.md](components/teleport.md): the Teleport cluster config in `compute/deployments/management/teleport-cluster/` and its wrapper chart in `compute/charts/teleport-cluster/`, the `teleport-config` chart in `compute/charts/teleport-config/`, its AWS resources, its login path and the application service that gives access to AWS.
