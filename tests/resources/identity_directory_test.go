package tests

import (
	"fmt"
	"testing"

	"github.com/Kong/shared-speakeasy/hclbuilder"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/kong/terraform-provider-konnect-beta/internal/provider"
	"github.com/stretchr/testify/require"
)

// providerFactoryBetaOnly contains only konnect-beta, used when ExternalProviders provides konnect
var providerFactoryBetaOnly = map[string]func() (tfprotov6.ProviderServer, error){
	"konnect-beta": providerserver.NewProtocol6WithError(provider.New("")()),
}

func TestIdentityDirectory(t *testing.T) {
	serverHost, serverPort, serverScheme := providerConfigFromEnv()
	providerConfigTemplate := "%s://%s:%d"

	t.Run("Identity Directory CRUD", func(t *testing.T) {
		builder := hclbuilder.NewWithProvider(
			hclbuilder.KonnectBeta,
			fmt.Sprintf(providerConfigTemplate, serverScheme, serverHost, serverPort),
		)
		builder.ProviderProperty = hclbuilder.KonnectBeta
		controlPlane, err := hclbuilder.FromString(`
			resource "konnect_gateway_control_plane" "test_cp_for_directory" {
				name          = "tf-test-cp-for-identity-directory"
				cloud_gateway = false
			}
		`)
		require.NoError(t, err)

		// Create identity directory with allowed_control_planes referencing the control plane
		identityDirectory, err := hclbuilder.FromString(`
			resource "konnect_identity_directory" "test_directory_with_cp" {
				provider = konnect-beta

				name        = "tf-test-directory-with-allowed-cp"
				description = "Test directory with allowed control planes"

				allow_all_control_planes = true
				allowed_control_planes   = [konnect_gateway_control_plane.test_cp_for_directory.id]
			}
		`)
		require.NoError(t, err)

		// Children of the directory live in one test so only a single directory is used (org quota).
		children, err := hclbuilder.FromFile("testdata/TestIdentityDirectory/children.tf")
		require.NoError(t, err)
		identityDirectoryWithChildren := func() *hclbuilder.Builder {
			return builder.Upsert(controlPlane).Upsert(identityDirectory).Upsert(children)
		}

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: providerFactoryBetaOnly,
			ExternalProviders: map[string]resource.ExternalProvider{
				"konnect": {Source: "kong/konnect"},
			},
			Steps: []resource.TestStep{
				{
					Config: identityDirectoryWithChildren().Build(),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(
								"konnect_identity_directory.test_directory_with_cp",
								plancheck.ResourceActionCreate,
							),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(
							"konnect_identity_directory.test_directory_with_cp",
							"name",
							"tf-test-directory-with-allowed-cp",
						),
						resource.TestCheckResourceAttr(
							"konnect_identity_directory.test_directory_with_cp",
							"allow_all_control_planes",
							"true",
						),
						resource.TestCheckResourceAttr(
							"konnect_identity_directory.test_directory_with_cp",
							"allowed_control_planes.#",
							"1",
						),
						// Verify the control plane ID matches between the control plane and identity directory
						resource.TestCheckResourceAttrPair(
							"konnect_identity_directory.test_directory_with_cp",
							"allowed_control_planes.0",
							"konnect_gateway_control_plane.test_cp_for_directory",
							"id",
						),
						// Children of the directory
						resource.TestCheckResourceAttr("konnect_identity_group.my_group", "name", "tf-test-group"),
						resource.TestCheckResourceAttr("konnect_identity_principal.my_principal", "type", "agent"),
						resource.TestCheckResourceAttrSet("konnect_identity_group_membership.my_membership", "directory_id"),
						resource.TestCheckResourceAttr("konnect_identity_principal_api_key.my_principal_api_key", "name", "tf-test-principal-key"),
						resource.TestCheckResourceAttr("konnect_identity_group_api_key.my_group_api_key", "name", "tf-test-group-key"),
						resource.TestCheckResourceAttr("konnect_identity_principal_basic_auth.my_basic_auth", "username", "tf-test-basic-user"),
						resource.TestCheckResourceAttrSet("konnect_identity_principal_basic_auth_password.my_basic_auth_password", "id"),
						resource.TestCheckResourceAttr("konnect_identity_trusted_idp.my_trusted_idp", "issuer_url", "https://acme.okta.com/oauth2/default"),
						resource.TestCheckResourceAttr("konnect_identity_vault_key.my_vault_key", "name", "tf-test-vault-key"),
						resource.TestCheckResourceAttr("konnect_identity_vault_provider.my_vault_provider", "name", "tf-test-vault-provider"),
					),
				},
				{
					Config: identityDirectoryWithChildren().Build(),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
				{
					Config: builder.Upsert(controlPlane).Upsert(
						identityDirectory.AddAttribute("description", `"Updated description for directory with control planes"`),
					).Upsert(children).Build(),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(
								"konnect_identity_directory.test_directory_with_cp",
								plancheck.ResourceActionUpdate,
							),
						},
					},
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(
							"konnect_identity_directory.test_directory_with_cp",
							"description",
							"Updated description for directory with control planes",
						),
					),
				},
				{
					Config: identityDirectoryWithChildren().Build(),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectEmptyPlan(),
						},
					},
				},
			},
		})
	})
}
