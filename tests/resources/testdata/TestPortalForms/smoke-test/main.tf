resource "konnect_portal" "my_portal" {
  provider                = konnect-beta
  name                    = "tf-test-portal-forms"
  auto_approve_developers = false
}

resource "konnect_portal_form" "my_portalform" {
  provider  = konnect-beta
  portal_id = konnect_portal.my_portal.id

  developer_registration = {
    status = "published"
    fields = [
      {
        text = {
          name     = "full_name"
          label    = "name"
          required = true
        }
      },
      {
        email = {
          name     = "email"
          label    = "email"
          required = true
        }
      },
      {
        submit = {
          name  = "submit"
          value = "x"
        }
      },
    ]
  }
}

resource "konnect_portal_developer" "my_portaldeveloper" {
  provider              = konnect-beta
  portal_id             = konnect_portal.my_portal.id
  email                 = "tftestformdev@example.com"
  full_name             = "TFTest Form Developer"
  send_invitation_email = false
  status                = "approved"

  depends_on = [konnect_portal_form.my_portalform]
}

resource "konnect_portal_team" "my_portalteam" {
  provider    = konnect-beta
  portal_id   = konnect_portal.my_portal.id
  name        = "tf-test-team"
  description = "TF test team"
}

resource "konnect_portal_team_developer" "my_portalteamdeveloper" {
  provider     = konnect-beta
  portal_id    = konnect_portal.my_portal.id
  team_id      = konnect_portal_team.my_portalteam.id
  developer_id = konnect_portal_developer.my_portaldeveloper.id
}
