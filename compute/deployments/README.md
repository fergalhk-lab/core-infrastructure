# Deployments

This directory holds the config of each app that ArgoCD deploys.
A pipeline writes one ArgoCD ApplicationSet for each app and pushes it to the `k8s-deployments` repo.
ArgoCD renders each Helm chart itself.
It reads the chart and the values file from this repo, at the commit that the pipeline rendered from.
Apps are organised in groups, and each group binds to clusters through a label selector.

## Source layout

```
compute/deployments/
  meta.yaml                    # lists the groups
  {group}/{app}/config.yaml    # the chart and the sync settings of the app
  {group}/{app}/values.yaml    # Helm values. Optional.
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
- Each directory in `compute/deployments/` is a group in `meta.yaml`.

A group without a directory, or with a directory that has no app directories, is valid.
It deploys no apps and gets no ApplicationSet.

## From group to Application

The renderer writes one kind of output:

```
appsets/{group}-{app}.yaml           # one ArgoCD ApplicationSet for each app
```

Each ApplicationSet has only a `clusters` generator.
The generator matches every cluster that the group selector selects.
Each matched cluster becomes one Application named `{group}-{cluster}-{app}`.
For example, the `podinfo` app in the `management` group becomes `management-{cluster}-podinfo`.
Each Application has a list of `sources`:

- The chart. A remote chart uses the repo URL, the chart name and the chart version. A local chart uses the path in this repo at `HEAD`.
- A `ref: values` source for this repo at `HEAD`. The renderer adds it only when the app has a `values.yaml`.

The Helm release name is `name`.
ArgoCD reads `values.yaml` as a plain Helm values file, from `$values/compute/deployments/{group}/{app}/values.yaml`.
ArgoCD resolves `HEAD` to the latest commit of the default branch.
Two apps must not give the same `{group}-{app}` name.
For example, the app `c` in group `a-b` and the app `b-c` in group `a` both give `a-b-c`.
The render command stops with an error in that case.

## Chart config

Each app has one directory, `compute/deployments/{group}/{app}/`.
The directory name must equal `name`.
The directory must hold a `config.yaml` file.
A directory in `{group}/` without `config.yaml` stops the render with an error.
The render command skips plain files in `{group}/`.
`config.yaml` does not accept any other key than the keys in the table.
A `values` key or an `extraObjects` key is an error.
The app is deployed to the namespace in `namespace`, which defaults to `name`. The renderer does not create the namespace.

| Field | Meaning |
|---|---|
| `name` | The Helm release name. Required. |
| `namespace` | The Helm namespace. It must be a DNS label. Defaults to `name`. |
| `chart.source` | A Helm repo URL, an OCI registry path (`oci://<registry path>`), or a path to a local chart. A local path is relative to the directory of `config.yaml`, and it must stay inside this repo. Required. |
| `chart.name` | The chart name in the repo or under the OCI registry path. Defaults to `name`. |
| `chart.version` | The chart version. Required for a repo URL and for an OCI path. |
| `syncOptions.prune` | Optional boolean. Defaults to `true`. `false` stops ArgoCD from automatically deleting objects that leave the chart output. |
| `syncOptions.respectIgnoreDifferences` | Optional boolean. Defaults to `false`. `true` adds the sync option `RespectIgnoreDifferences=true`. A sync then keeps the live value of each field that an `ignoreDifferences` rule names. |

`values.yaml` is a plain Helm values file.
It is optional.
ArgoCD does not process it as a template.

An app that needs extra objects, such as an ExternalSecret, uses a wrapper chart in `compute/charts/{app}/`.
The wrapper has the upstream chart as a dependency in `Chart.yaml`, and the extra objects in `templates/`.
Commit `Chart.lock`.
The values of the upstream chart go below the name of the dependency in `values.yaml`.

Example `config.yaml`:

```yaml
name: podinfo
chart:
  source: https://stefanprodan.github.io/podinfo
  version: 6.17.0
```

Example `values.yaml` in the same directory:

```yaml
replicaCount: 1
```

An OCI example. ArgoCD pulls `oci://public.ecr.aws/aws-controllers-k8s/iam-chart`.

```yaml
name: ack-iam-controller
chart:
  source: oci://public.ecr.aws/aws-controllers-k8s
  name: iam-chart
  version: 1.13.0
```

## Namespaces

The `common/namespaces/values.yaml` file holds the list of namespaces.
The `namespaces` chart in `compute/charts/namespaces/` creates them.
Every cluster gets every namespace.
To use a new namespace, add an entry to the list.
This includes the namespace of a new cluster config in `clusters/`.
An entry can have `labels` and `annotations`.
ArgoCD never deletes a namespace.
After you remove an entry, ArgoCD does not delete the namespace, because of the `Prune=false,Delete=false` annotation.
The `namespaces` Application shows `OutOfSync` until a person deletes the namespace by hand.
The config sets `syncOptions.prune: false`, so the `namespaces` Application has `automated.prune: false`.
This setting does not clear the `OutOfSync` state, and it is a second guard next to the `Prune=false` annotation.
The list must not hold `kube-system` or `default`.

## Render locally

To render the ApplicationSets, run this command.
It needs no network access.

```bash
out="$(mktemp -d)"
go run ./util/render-deployments -deployments compute/deployments -output "$out"
find "$out" -type f | sort
```

To render the chart of one app, run this command.
It needs `helm`.
A remote chart needs network access.
A local chart also needs network access, because the command runs `helm dependency build` for the dependencies of the chart.

```bash
go run ./util/render-chart -config compute/deployments/{group}/{app}/config.yaml
```
