---
sources:
  - compute/charts/kyverno-policies/
  - compute/deployments/common/kyverno-policies/
  - compute/deployments/common/kyverno/
---

# kyverno-policies chart

## Purpose

Kyverno runs on all clusters. The `kyverno-policies` chart holds all Kyverno policies of the repository.

## How it works

`compute/deployments/common/kyverno/config.yaml` deploys Kyverno from its upstream chart. The file sets the chart version. Of the controllers, only the admission controller runs. `compute/deployments/common/kyverno/values.yaml` disables the background controller, the cleanup controller and the reports controller.

`compute/deployments/common/kyverno-policies/config.yaml` deploys the local chart in `compute/charts/kyverno-policies/`. The chart has no values. The config sets `namespace: kyverno` because the objects are cluster-scoped and the app needs an output directory. Both configs are in the `common` group, so every cluster gets both Applications.

`compute/charts/kyverno-policies/templates/ack-iam.yaml` holds two policies for the ACK IAM controller. Each policy matches the `roles` and `policies` resources of the API group `iam.services.k8s.aws`, version `v1alpha1`, on `CREATE` and `UPDATE`. The match uses the API group, so the RBAC `Role` kind and the Kyverno `Policy` kind do not match.

- `MutatingPolicy/ack-iam-defaults` adds `spec.path` to a `Role` or a `Policy` when the field is absent. It adds `spec.permissionsBoundary` to a `Role` when the field is absent. It does not change a value that is present.
- `ValidatingPolicy/ack-iam-restrictions` denies a `Role` or a `Policy` whose `spec.path` is not the IAM path. It denies a `Role` whose `spec.permissionsBoundary` is not the boundary ARN. It denies a `Role` that has `spec.permissionsBoundaryRef`.

The template holds the IAM path and the boundary ARN as literals. Read them in the file.

Both policies have `failurePolicy: Fail` and no background evaluation. When the Kyverno admission controller is stopped, the API server rejects each create and update of an ACK `Role` or `Policy`. Other objects are not affected.

## Relationships

- [../flows/auth-and-identity.md](../flows/auth-and-identity.md) covers the AWS side: the permissions boundary policy and the role of the ACK IAM controller.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) explains how ArgoCD reads the output.
- [render-chart.md](render-chart.md) explains the local chart source and the `namespace` field.

## Intent

- Kyverno is in `common` because it must run on all clusters. Evidence: statement from the user, 2026-12-03.
- All Kyverno policies of the repository go in this chart. Evidence: statement from the user, 2026-12-03.
- The IAM path and the boundary ARN are literals in the template. A chart value is extracted only when a need for it exists. Evidence: statement from the user, 2026-12-03.
- A separate validating policy blocks a wrong path or boundary. Evidence: statement from the user, 2026-12-03.
- The mutation exists so that authors do not write the path and the boundary. Evidence: statement from the user, 2026-12-03.

## Gotchas

- AWS IAM is the guard, not Kyverno. The policies only set defaults and give an early error. A person who can bypass the admission webhook still meets the limits in AWS.
- The boundary ARN in the template is a literal. It must agree with the name of the boundary policy that Terraform creates. See [../flows/auth-and-identity.md](../flows/auth-and-identity.md).
- The policies also go to clusters without the ACK kinds. The Kyverno documentation does not say whether a policy that names an absent resource becomes ready. This is not confirmed.
- The mutation adds only absent fields. A replaced value could keep the ArgoCD Application `OutOfSync`, because the live value would differ from the value in Git.
- ArgoCD can show an ACK object as `OutOfSync` when the mutation adds a field that the manifest in Git does not have. This is not checked until the first deploy.
- The `kyverno apply` command of the Kyverno CLI can evaluate both policies offline. It logs "no schema" errors for the ACK kinds and still gives the right result.
- The ACK controller adds and removes its finalizer with an update. The failure policy is `Fail` and there is one admission controller replica. That update fails while Kyverno is stopped or restarts. An ACK object in deletion then waits until Kyverno is back.
- The Kyverno webhooks do not cover the namespaces that the chart excludes by default. These are `kube-system` and `kyverno`. An ACK object in one of them gets no defaults and no early error. AWS rejects the role.
