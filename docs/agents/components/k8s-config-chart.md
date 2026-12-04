---
sources:
  - compute/charts/k8s-config/
  - compute/deployments/common/k8s-config/
---

# k8s-config chart

## Purpose

The `k8s-config` chart holds Kubernetes config that applies to the whole cluster. Every cluster gets it. Its first content is the RBAC that lets each kubelet request service account tokens with the audience `sts.amazonaws.com`. Without that RBAC, a pod with no AWS token volume cannot pull an image from ECR.

## How it works

**The RBAC.** `compute/charts/k8s-config/templates/kubelet-sts-token-audience.yaml` holds a ClusterRole and a ClusterRoleBinding, both named `kubelet-sts-token-audience`. The role grants the verb `request-serviceaccounts-token-audience` on the resource `sts.amazonaws.com` in the core API group. The binding gives the role to the group `system:nodes`. The chart has no values.

**Why the nodes need it.** Before each pull from ECR, the kubelet ECR credential provider requests a token for the ServiceAccount of the pod. The token is bound to the pod and has the audience `sts.amazonaws.com`. See [../flows/auth-and-identity.md](../flows/auth-and-identity.md). The `NodeRestriction` admission plugin admits a token request from a node only when one of these conditions is true:

- A volume of the pod uses the audience. The [pod identity webhook](pod-identity-webhook.md) adds such a volume to a pod whose ServiceAccount has the annotation `eks.amazonaws.com/role-arn`. The [application chart](application-chart.md) sets this annotation when a workload has `iamRoleARN`.
- RBAC grants the node the verb `request-serviceaccounts-token-audience` on a resource with the name of the audience. This chart grants it.

When neither condition is true, the kubelet log has this error, and the pull fails with "no basic auth credentials":

```
serviceaccounts "sync-apps-01" is forbidden: audience "sts.amazonaws.com" not found in pod spec volume,
system:node:management-k8s is not authorized to request tokens for this audience
```

**Deployment.** `compute/deployments/common/k8s-config/config.yaml` deploys the chart. The config is in the `common` group, so every cluster gets the Application. The config sets `namespace: default` because the objects are cluster-scoped and `default` always exists. The generated ApplicationSet is `appsets/common-k8s-config.yaml`.

## Relationships

- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) describes the ECR pull role and the credential provider.
- [firewall-sync.md](firewall-sync.md) has CronJobs with no AWS token volume. They need this chart to pull their image.
- [render-deployments.md](render-deployments.md) renders the config like any other chart.

## Intent

- The chart is named `k8s-config`. It holds config for the whole cluster and deploys through the `common` group. Evidence: statement from the user, 2026-12-03.
- The RBAC fixes ECR pulls for every pod in the cluster, and not only for pods of one chart. The owner rejected a change to the `application` chart that adds a token volume to each pod. Evidence: statement from the user, 2026-12-03.
- The rule has no `resourceNames`, so that every service can pull with no extra edit. Evidence: statement from the user, 2026-12-03.

## Gotchas

- A node can get an `sts.amazonaws.com` token for the ServiceAccount of each pod that is scheduled on it, also when the pod has no AWS token volume. `NodeRestriction` still requires that the token is bound to such a pod. Such a token can assume any IAM role that trusts the cluster issuer for that ServiceAccount. The owner accepted this risk while the cluster has one node.
- Clusters that do not run the ECR credential provider also get the RBAC. It has no effect there.
