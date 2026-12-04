---
sources:
  - compute/charts/namespaces/
  - compute/deployments/common/namespaces/
---

# namespaces chart

## Purpose

The `namespaces` chart creates every Namespace that the other Applications use. One Application owns all Namespaces. Two or more releases can therefore share one namespace.

## How it works

The list is the `namespaces` value in `compute/deployments/common/namespaces/values.yaml`. Each entry has a `name` and can have `labels` and `annotations`. The template in `compute/charts/namespaces/templates/namespaces.yaml` writes one Namespace for each entry.

The template calls `fail` when an entry has no `name`. It also calls `fail` for `kube-system` and `default`, because those namespaces always exist.

The template merges the entry annotations with `argocd.argoproj.io/sync-options: Prune=false,Delete=false`. The chart value wins over an entry value for that key.

The config is in the `common` group, so every cluster gets the Application. The config sets `namespace: default` because the objects are cluster-scoped and `default` always exists. The generated ApplicationSet is `appsets/common-namespaces.yaml`.

The config also sets `syncOptions.prune: false`. The `namespaces` Application therefore has `automated.prune: false`.

## Relationships

- [render-deployments.md](render-deployments.md) renders the config like any other chart. Its ApplicationSet retries a sync, because an app can sync before this chart creates its namespace.
- [render-chart.md](render-chart.md) explains the `namespace` field and why the renderer creates no Namespace.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) explains how ArgoCD reads the output.

## Intent

- One Application owns all Namespaces, so that two or more releases can share a namespace. Evidence: statement from the user, 2026-11-28.
- Every cluster gets every namespace, including unused ones. Evidence: statement from the user, 2026-11-28.
- ArgoCD never deletes a namespace. The `Delete=false` annotation is a decision of the designer. Evidence: shared namespaces design specification of 2026-11-28 (not in git).
- The owner plans to move all cluster configs of the `clusters` group into one namespace later. Until then, a person adds each cluster namespace to the list. Evidence: statement from the user, 2026-11-28.
- The owner disabled automated prune for the `namespaces` Application. Evidence: statement from the user, 2026-12-03.

## Gotchas

- An app that names an unlisted namespace fails at sync time, not at render time.
- After a person removes an entry, ArgoCD does not delete the namespace, because of the `Prune=false,Delete=false` annotation. The `namespaces` Application shows `OutOfSync` until a person deletes the namespace by hand.
- The `syncOptions.prune: false` setting does not clear the `OutOfSync` state after a person removes an entry. It is a second guard next to the `Prune=false` annotation.
