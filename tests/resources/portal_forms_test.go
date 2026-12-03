package tests

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestPortalForms(t *testing.T) {
	t.Run("smoke-test", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			Steps: []resource.TestStep{
				{
					ProtoV6ProviderFactories: providerFactory,
					ConfigDirectory:          config.TestNameDirectory(),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("konnect_portal_form.my_portalform", "developer_registration.status", "published"),
						resource.TestCheckResourceAttr("konnect_portal_developer.my_portaldeveloper", "email", "tftestformdev@example.com"),
						resource.TestCheckResourceAttr("konnect_portal_team.my_portalteam", "name", "tf-test-team"),
						resource.TestCheckResourceAttrSet("konnect_portal_team_developer.my_portalteamdeveloper", "developer_id"),
					),
				},
			},
		})
	})
}
