# Deployments

This directory holds the Helm chart configs for the apps that ArgoCD deploys.
A pipeline renders each chart to plain YAML and pushes the YAML to the `k8s-deployments` repo.
ArgoCD deploys from that repo.
Apps are organised in groups, and each group binds to clusters through a label selector.
All clusters in a group get identical manifests.

## Source layout

```
deployments/
  meta.yaml                    # lists the groups
  {group}/charts/{app}.yaml    # one chart config for each app
```

## meta.yaml

`meta.yaml` has one top-level key, `groups`.
Each entry in `groups` has these fields:

- `name`: the group name. It is also the name of the group directory.
- `clusterSelector`: a Kubernetes label selector. ArgoCD deploys the group to every cluster that matches.

The loader enforces these rules:

- There is at least one group.
- Each group name is a DNS label of 63 characters or fewer.
- Group names are unique.
- Unknown keys in `meta.yaml` are an error.
- Each directory in `deployments/` is a group in `meta.yaml`.

A group without a directory, or without a `charts/` directory, is valid.
It deploys no apps and gets no ApplicationSet.

## From group to Application

The renderer writes two kinds of output:

```
appsets/{group}-{app}.yaml           # one ArgoCD ApplicationSet for each app
groups/{group}/{namespace}/{app}/manifest.yaml   # chart output, then extraObjects
```

Each ApplicationSet has only a `clusters` generator.
The generator matches every cluster that the group selector selects.
Each matched cluster becomes one Application named `{group}-{cluster}-{app}`.
For example, the `podinfo` app in the `management` group becomes `management-{cluster}-podinfo`.
Two apps must not give the same `{group}-{app}` name.
For example, the app `c` in group `a-b` and the app `b-c` in group `a` both give `a-b-c`.
The render command stops with an error in that case.

## Chart config

Each app has one file, `deployments/{group}/charts/{app}.yaml`.
The file name without `.yaml` must equal `name`.
The render command reads each regular file with the extension `.yaml` in `{group}/charts/`.
It skips any other file, such as a `.yml` file or a symbolic link.
A directory in `{group}/charts/` stops the render with an error.
The app is deployed to the namespace in `namespace`, which defaults to `name`. The renderer does not create the namespace.

| Field | Meaning |
|---|---|
| `name` | The Helm release name. Required. |
| `namespace` | The Helm namespace and the output directory. It must be a DNS label. Defaults to `name`. |
| `chart.source` | A Helm repo URL, an OCI registry path (`oci://<registry path>`), or a path to a local chart. A local path is relative to the config file. Required. |
| `chart.name` | The chart name in the repo or under the OCI registry path. Defaults to `name`. |
| `chart.version` | The chart version. Required for a repo URL and for an OCI path. |
| `values` | Helm values. |
| `extraObjects` | A list of extra Kubernetes objects. The renderer appends them after the chart output. |
| `syncOptions.prune` | Optional boolean. Defaults to `true`. `false` stops ArgoCD from automatically deleting objects that leave the chart output. |
| `syncOptions.respectIgnoreDifferences` | Optional boolean. Defaults to `false`. `true` adds the sync option `RespectIgnoreDifferences=true`. A sync then keeps the live value of each field that an `ignoreDifferences` rule names. |

Example:

```yaml
name: podinfo
chart:
  source: https://stefanprodan.github.io/podinfo
  version: 6.17.0
values:
  replicaCount: 1
```

An OCI example. The renderer pulls `oci://public.ecr.aws/aws-controllers-k8s/iam-chart`.

```yaml
name: ack-iam-controller
chart:
  source: oci://public.ecr.aws/aws-controllers-k8s
  name: iam-chart
  version: 1.13.0
```

## Namespaces

The `common/charts/namespaces.yaml` file holds the list of namespaces.
The `namespaces` chart in `charts/namespaces/` creates them.
Every cluster gets every namespace.
To use a new namespace, add an entry to the list.
This includes the namespace of a new cluster config in `clusters/charts/`.
An entry can have `labels` and `annotations`.
ArgoCD never deletes a namespace.
After you remove an entry, ArgoCD does not delete the namespace, because of the `Prune=false,Delete=false` annotation.
The `namespaces` Application shows `OutOfSync` until a person deletes the namespace by hand.
The config sets `syncOptions.prune: false`, so the `namespaces` Application has `automated.prune: false`.
This setting does not clear the `OutOfSync` state, and it is a second guard next to the `Prune=false` annotation.
The list must not hold `kube-system` or `default`.

## Render locally

This command needs `helm` and network access for remote charts.

```bash
out="$(mktemp -d)"
go run ./util/render-deployments -deployments deployments -output "$out"
find "$out" -type f | sort
```
