module "authmeta" {
  source            = "../../common/terraform-modules/authmeta"
  enable_cloudflare = true
}

provider "cloudflare" {
  api_token = module.authmeta.cloudflare_api_key
}
