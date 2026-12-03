resource "konnect_ai_gateway" "my_aigateway" {
  provider     = konnect-beta
  display_name = "TF Test AIGW - datastore token-vault"
  name         = "tf-test-aigw-datastore-token-vault"
}

resource "konnect_ai_gateway_datastore" "my_aigatewaydatastore" {
  provider   = konnect-beta
  gateway_id = konnect_ai_gateway.my_aigateway.id
  token_vault = {
    name         = "tf-test-token-vault"
    display_name = "TF Test Token Vault"
    config = {
      directory       = "tf-test-tokens"
      current_version = "v1"
      keys = [
        {
          key     = "{vault://tf-test-vault/token-vault-key-v1}"
          version = "v1"
        }
      ]
    }
  }
}
