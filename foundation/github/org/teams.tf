locals {
  teams = {
    "admins" = {
      maintainers = ["fergalhk"]
    }
  }
}

resource "github_team" "teams" {
  for_each = local.teams

  name    = each.key
  privacy = "closed"
}

resource "github_team_members" "teams" {
  for_each = local.teams

  team_id = github_team.teams[each.key].id

  dynamic "members" {
    for_each = toset(each.value.maintainers)

    content {
      username = members.value
      role     = "maintainer"
    }
  }
}
