resource "konnect_identity_group" "my_group" {
  provider     = konnect-beta
  directory_id = konnect_identity_directory.test_directory_with_cp.id
  name         = "tf-test-group"
  type         = "group"
}

resource "konnect_identity_principal" "my_principal" {
  provider     = konnect-beta
  directory_id = konnect_identity_directory.test_directory_with_cp.id
  display_name = "tf-test-principal"
  type         = "agent"
}

resource "konnect_identity_group_membership" "my_membership" {
  provider     = konnect-beta
  directory_id = konnect_identity_directory.test_directory_with_cp.id
  group_id     = konnect_identity_group.my_group.id
  member = {
    id   = konnect_identity_principal.my_principal.id
    type = "principal"
  }
}

resource "konnect_identity_principal_api_key" "my_principal_api_key" {
  provider     = konnect-beta
  directory_id = konnect_identity_directory.test_directory_with_cp.id
  principal_id = konnect_identity_principal.my_principal.id
  name         = "tf-test-principal-key"
  type         = "v1"
}

resource "konnect_identity_group_api_key" "my_group_api_key" {
  provider     = konnect-beta
  directory_id = konnect_identity_directory.test_directory_with_cp.id
  group_id     = konnect_identity_group.my_group.id
  name         = "tf-test-group-key"
  type         = "v1"
}

resource "konnect_identity_principal_basic_auth" "my_basic_auth" {
  provider     = konnect-beta
  directory_id = konnect_identity_directory.test_directory_with_cp.id
  principal_id = konnect_identity_principal.my_principal.id
  username     = "tf-test-basic-user"
}

resource "konnect_identity_principal_basic_auth_password" "my_basic_auth_password" {
  provider      = konnect-beta
  directory_id  = konnect_identity_directory.test_directory_with_cp.id
  principal_id  = konnect_identity_principal.my_principal.id
  basic_auth_id = konnect_identity_principal_basic_auth.my_basic_auth.id
}

resource "konnect_identity_trusted_idp" "my_trusted_idp" {
  provider     = konnect-beta
  directory_id = konnect_identity_directory.test_directory_with_cp.id
  display_name = "tf-test-trusted-idp"
  issuer_url   = "https://acme.okta.com/oauth2/default"
  jwks_uri     = "https://acme.okta.com/oauth2/default/v1/keys"
}

resource "konnect_identity_vault_key" "my_vault_key" {
  provider     = konnect-beta
  directory_id = konnect_identity_directory.test_directory_with_cp.id
  name         = "tf-test-vault-key"
  public_key   = "-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAvn9ZC6N1AcOjmxq4IqBy\nAmPRy4apxTkAyiUX7JD8BA8XMNW1gmzip3CmboaR4t6AwPpffsnS52xsbC2hplX/\nxa+SnwurPW8nm4YwNL/SPvy0rOVC/sSG8rVlk6J9Ox1CNVjm4811YSXb5aj6eO/G\nneg+RXRCnnPzClk+Edobe6DP7DwPspQktt21WOaxAMuWFow/yhoVhi2BZARckthv\nMKa+Eol/v9BNkd3E+gJKBYqr/FSjpuZff+/BVdXoiLbjKdW3NBdgHAkUE1uCRGks\nhsTkbY7ZVo0qquBXe75MkJvnFdtLvgXR0IqA5qN3wYamatZYlTpSghisoUFgH8ym\nHwIDAQAB\n-----END PUBLIC KEY-----"
}

resource "konnect_identity_vault_provider" "my_vault_provider" {
  provider        = konnect-beta
  directory_id    = konnect_identity_directory.test_directory_with_cp.id
  name            = "tf-test-vault-provider"
  template_name   = "github"
  credential_type = "user"
  client_id       = "tf-test-client-id"
  client_secret   = "tf-test-client-secret"
}
