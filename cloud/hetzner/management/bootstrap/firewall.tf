resource "hcloud_firewall" "cloudflare_ingress" {
  name = "cloudflare-ingress"

  # firewall-sync owns the rules. See compute/deployments/management/firewall-sync/values.yaml.
  lifecycle {
    ignore_changes = [rule]
  }
}

# Users connect directly to Teleport on this port.
# firewall-sync removes other rules from cloudflare-ingress, so this firewall holds the rule.
# Keep this firewall and cloudflare-ingress attached to the server together. See firewall_ids in k8s.tf.
resource "hcloud_firewall" "teleport_ingress" {
  name = "teleport-ingress"

  rule {
    direction  = "in"
    protocol   = "tcp"
    port       = "3080"
    source_ips = ["0.0.0.0/0", "::/0"]
  }
}
