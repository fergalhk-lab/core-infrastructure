---
sources:
  - compute/charts/pod-identity-webhook/
  - compute/deployments/common/pod-identity-webhook/
---

# pod-identity-webhook chart

## Purpose

The `pod-identity-webhook` chart installs the AWS `amazon-eks-pod-identity-webhook` on every cluster. The webhook adds the AWS environment variables and the token volume to a pod. A workload then needs only the annotation `eks.amazonaws.com/role-arn` on its ServiceAccount. The annotation replaces the hand-written environment variables and the projected token volume.

## How it works

**The mutation.** The webhook gets each pod CREATE request. It reads the ServiceAccount of the pod. If the ServiceAccount has the annotation `eks.amazonaws.com/role-arn`, the webhook adds `AWS_ROLE_ARN`, `AWS_WEB_IDENTITY_TOKEN_FILE` and a projected token volume to the pod. A pod whose ServiceAccount has no annotation stays unchanged. The chart keeps the upstream defaults for the audience, the token path, the token expiry and the annotation prefix. The image and the flags are in `compute/charts/pod-identity-webhook/templates/deployment.yaml`.

**The objects.** The chart has one Deployment with one replica, one Service, a ServiceAccount, a ClusterRole and a ClusterRoleBinding. The role only reads ServiceAccounts. The webhook runs with `--in-cluster=false`, so it manages no Secrets and no certificate signing requests.

**The certificate.** `templates/certificate.yaml` holds a self-signed cert-manager Issuer and a Certificate. The `dnsNames` of the Certificate contain the Service name that the API server calls. The Deployment mounts the Secret of the Certificate. The container listens on port 8443 because it runs as non-root. The Service listens on port 443 and sends traffic to the container.

**The CA injection.** The MutatingWebhookConfiguration in `templates/mutatingwebhook.yaml` has the annotation `cert-manager.io/inject-ca-from`. The cert-manager `cainjector` writes the CA of the Certificate into `caBundle`. The value of the annotation is the namespace and the name of the Certificate.

**The namespace exclusion.** The `namespaceSelector` excludes the namespace `pod-identity-webhook`. The webhook pods are then not subject to the webhook. Without the exclusion, the webhook pods would wait for a webhook that is not yet running.

**Deployment.** `compute/deployments/common/pod-identity-webhook/config.yaml` deploys the chart. The config is in the `common` group, so every cluster gets the Application. The [namespaces chart](namespaces-chart.md) creates the namespace. The list is in `compute/deployments/common/namespaces/values.yaml`.

## Relationships

- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) describes the roles that a pod assumes with the token.
- [namespaces-chart.md](namespaces-chart.md) creates the namespace `pod-identity-webhook`.
- [render-deployments.md](render-deployments.md) renders the config like any other chart.
- [../roadmap.md](../roadmap.md) lists the CAPI clusters that have no IAM OIDC provider.

## Intent

- The webhook removes the manual IRSA wiring. A workload needs only the ServiceAccount annotation. Evidence: statement from the user, 2026-12-04.
- The deployment is in `common`, so that every cluster gets the webhook. Evidence: statement from the user, 2026-12-04.
- The chart is local, because the user does not want third-party charts. Evidence: statement from the user, 2026-12-04.
- The consumers move to the annotation in a stacked follow-up pull request. A failed install of the webhook then breaks nothing. Evidence: statement from the user, 2026-12-04.
- The webhook has `failurePolicy: Ignore`, so that a failed install does not stop pods from starting. Evidence: design specification of 2026-12-04, which is not in git.

## Gotchas

- Because of `failurePolicy: Ignore`, a broken webhook gives pods no credentials and no error. A wrong `dnsNames` entry or a wrong `inject-ca-from` value causes this. Check that `caBundle` is not empty.
- The first sync on a new cluster can fail until cert-manager installs its CRDs. The next sync succeeds.
- CAPI clusters have no IAM OIDC provider yet, so no role can trust their tokens. See [../roadmap.md](../roadmap.md).
- Five consumers still have hand-written IRSA wiring. They are `compute/deployments/management/external-secrets/values.yaml`, `compute/deployments/management/teleport-cluster/values.yaml`, `compute/deployments/management/teleport-config/values.yaml`, `compute/deployments/management/ack-iam-controller/values.yaml` and `iamRoleARN` in `compute/charts/application/`.
- The follow-up pull request must remove the hand-written environment variables when it adds the annotation. Nobody has tested whether the webhook skips or duplicates them.
