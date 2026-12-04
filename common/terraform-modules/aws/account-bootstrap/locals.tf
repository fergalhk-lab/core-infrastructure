locals {
  # The IAM role of the Teleport application service on the management cluster.
  # The name is the default name of the pod-role call in security/teleport/app-service-role.tf.
  teleport_app_service_role_arn = "arn:aws:iam::740994137039:role/k8s-mgmt-teleport-teleport-kube-agent"

  # The roles that engineers assume through Teleport, and the managed policy of each.
  engineer_roles = {
    engineer-admin    = "arn:aws:iam::aws:policy/AdministratorAccess"
    engineer-readonly = "arn:aws:iam::aws:policy/ReadOnlyAccess"
  }
}
