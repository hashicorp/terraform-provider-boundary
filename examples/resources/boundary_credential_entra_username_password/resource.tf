resource "boundary_credential_store_static" "example" {
  name        = "example_static_credential_store"
  description = "My first static credential store!"
  scope_id    = boundary_scope.project.id
}

resource "boundary_credential_entra_username_password" "example_entra_username_password" {
  name                = "example_entra_username_password"
  description         = "My first Entra username password credential!"
  credential_store_id = boundary_credential_store_static.example.id
  username            = "jane.doe@contoso.onmicrosoft.com"
  password            = "my-password"
}
