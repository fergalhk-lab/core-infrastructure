---
sources:
  - compute/charts/pod-identity-webhook/
  - compute/deployments/common/pod-identity-webhook/
---

# pod-identity-webhook chart

## Purpose

The `pod-identity-webhook` chart installs the AWS `amazon-eks-pod-identity-webhook` on every cluster. The webhook adds the AWS environment variables and the token volume to a pod. A workload then needs only the annotation `eks.amazonaws.com/role-arn` on its ServiceAccount. The annotation replaces the hand-written environment variables and the projected token volume.

## How it works

**The mutation.** The webhook gets each pod CREATE request. It reads the ServiceAccount of the pod. If the ServiceAccount has the annotation `eks.amazonaws.com/role-arn`, the webhook adds `AWS_ROLE_ARN`, `AWS_WEB_IDENTITY_TOKEN_FILE` and a projected token volume to the pod. The webhook also sets `AWS_REGION` and `AWS_DEFAULT_REGION` from its `--aws-default-region` flag. The Teleport auth pod and the Teleport application service use these variables, because their values files set no region. A pod whose ServiceAccount has no annotation stays unchanged. A pod with the label `eks.amazonaws.com/skip-pod-identity-webhook` is not sent to the webhook. The chart keeps the upstream defaults for the audience, the token path, the token expiry and the annotation prefix. The webhook has a timeout of 3 seconds, so a webhook that is down delays each pod create for a short time only. The image and the flags are in `compute/charts/pod-identity-webhook/templates/deployment.yaml`.

**The objects.** The chart has one Deployment with one replica, one Service, a ServiceAccount, a ClusterRole and a ClusterRoleBinding. The role only reads ServiceAccounts. The webhook runs with `--in-cluster=false`, so it manages no Secrets and no certificate signing requests.

**The certificate.** `templates/certificate.yaml` holds a chain of cert-manager objects. A self-signed Issuer signs a long-lived CA Certificate. A CA Issuer uses the Secret of that CA Certificate. The CA Issuer signs the serving Certificate. The `dnsNames` of the serving Certificate contain the Service name that the API server calls. The Deployment mounts the Secret of the serving Certificate. The chain keeps the CA stable when the serving Certificate renews. A self-signed serving Certificate would change the trusted CA at each renewal. `caBundle` and the mounted Secret would then disagree for a short time. The container listens on port 8443 because it runs as non-root. The Service listens on port 443 and sends traffic to the container.

**The CA injection.** The MutatingWebhookConfiguration in `templates/mutatingwebhook.yaml` has the annotation `cert-manager.io/inject-ca-from`. The cert-manager `cainjector` writes the CA into `caBundle`. The value of the annotation is the namespace and the name of the CA Certificate.

**The namespace exclusion.** The `namespaceSelector` excludes the namespace `pod-identity-webhook`. The exclusion stops the webhook from calling itself while it starts or rolls out. Without the exclusion, each pod create of the webhook would wait for the timeout.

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
- The webhook has `failurePolicy: Ignore`, so that a failed install does not stop pods from starting. Evidence: statement from the user, 2026-12-04.
- The user keeps `failurePolicy: Ignore` and the default grace period after the consumers move to the annotation. Evidence: statement from the user, 2026-12-04.

## Gotchas

- Because of `failurePolicy: Ignore`, a broken webhook gives pods no credentials and no error. A wrong `dnsNames` entry or a wrong `inject-ca-from` value causes this. Check that `caBundle` is not empty.
- The first sync on a new cluster can fail until cert-manager installs its CRDs. ArgoCD retries the sync a limited number of times. See the retry in the generated ApplicationSet. If cert-manager is not ready before the retries end, a person must start a sync by hand.
- CAPI clusters have no IAM OIDC provider yet, so no role can trust their tokens. See [../roadmap.md](../roadmap.md).
- Five consumers use the annotation. They are External Secrets, the Teleport auth pod, the Teleport application service, the ACK IAM controller and the `application` chart through `iamRoleARN`. Each one has no hand-written AWS environment variables or token volume.
- A pod that starts before the webhook cache sees a new annotation gets no credentials and shows no error. Delete the pod, or run `kubectl rollout restart` on its workload. A container restart does not help.
- The image entrypoint is `go-runner`. The chart must set `command`, not `args`. With `args` only, the container runs `go-runner` with the flags and exits.
- The v0.6.19 source shows that the webhook skips existing environment variables only when the web-identity, region and STS keys are all present. It skips the volume only when a volume named `aws-iam-token` exists. This was read from the source and not tested on a cluster.
- A hand-wired volume with another name at the same `mountPath` gives a duplicate mount. The API server rejects the pod. `failurePolicy: Ignore` does not help, because the API server raises this error.
