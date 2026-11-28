---
sources:
  - deployments/apps/charts/istio-base.yaml
  - deployments/apps/charts/istiod.yaml
---

# Istio

## Purpose

These two chart configs deploy the Istio control plane to each cluster with the label `cluster-type: apps`. Istio runs in sidecar mode.

## How it works

Two releases share the namespace `istio-system`. The `apps` group in `deployments/meta.yaml` binds them to the clusters. The `namespaces` chart creates the namespace.

- `istio-base` holds the CRDs and the cluster-scoped base objects. It creates no pod.
- `istiod` holds the control plane and the injection templates. It creates one Deployment and one HorizontalPodAutoscaler.

The `values.resources` key in `istiod.yaml` sets the resources of the `istiod` container. The `values.global.proxy.resources` key sets the resources of each container that Istio injects. The `sidecar` injection template uses the same `resources` template for `istio-proxy` and for `istio-init`. The template does not read `global.proxy_init.resources`. The one value therefore covers both containers.

The chart default for `global.proxy.resources` has a CPU limit. Helm merges maps, so the config sets `limits.cpu` to `null` to remove it. The injection template drops nil values.

The files hold the chart version and the resource numbers. Refer to them.

## Relationships

- [namespaces-chart.md](namespaces-chart.md) creates `istio-system`. The name is in its list.
- [render-chart.md](render-chart.md) explains the chart config syntax.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) explains how the pipeline renders the configs and how ArgoCD deploys them.

## Intent

- The owner chose the minimum installation. It has `base` and `istiod` only. It has no gateway, no CNI chart and no ambient mode. Evidence: statement from the user, 2026-11-28.
- All pods must have resources. This includes the containers that Istio injects. Evidence: statement from the user, 2026-11-28.
- The resource numbers are first values that nobody measured. The designer chose them. Evidence: Istio design specification of 2026-11-28 (not in git).
- Unknown. What Istio must do on the apps clusters.

## Gotchas

- The two configs must have the same chart version.
- The chart repository `https://istio-release.storage.googleapis.com/charts` has no version after 1.30. The configs use `https://blob.istio.io/istio-release/charts`.
- The chart default for `global.waypoint.resources` has a CPU limit and unequal memory values. The configs do not change it. A waypoint proxy needs ambient mode or a Gateway API waypoint, and this change adds neither.
- No workload is in the mesh yet, because none of the four injection triggers is in use. A namespace label `istio-injection=enabled` or `istio.io/rev=default` starts injection for the pods in that namespace. A pod label `sidecar.istio.io/inject=true` or `istio.io/rev=default` starts injection for that pod. The `MutatingWebhookConfiguration` `istio-sidecar-injector` defines these four triggers.
- The `apps` group deploys only to a cluster whose ArgoCD cluster Secret has the label `cluster-type: apps`. Unknown. Which component puts that label on the Secret of a new cluster. See [capi-argocd-bootstrapper.md](capi-argocd-bootstrapper.md).
- Both configs set `base.validationFailurePolicy: Fail`. Without it, the chart renders the validating webhooks with `failurePolicy: Ignore`, and istiod patches the value to `Fail` when it is ready. The ApplicationSet uses `selfHeal` and server-side apply. ArgoCD would revert the patch, and istiod would patch it again. The explicit value removes the difference.
