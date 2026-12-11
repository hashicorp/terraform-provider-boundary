package provider

var fooAccountJwt = `
resource "boundary_auth_method_jwt" "foo" {
	name        = "test"
	description = "test account jwt auth method"
	scope_id    = boundary_scope.org1.id
	depends_on  = [boundary_role.org1_admin]

	issuer            = "%s"
	client_id         = "foo_id"
	client_secret     = "foo_secret"
	max_age           = 0
	api_url_prefix    = "http://localhost:9200"
	idp_ca_certs   = [
<<EOT
%s
EOT
	]
	allowed_audiences = ["foo_aud"]
	signing_algorithms = ["ES256"]
	account_claim_maps = ["oid=sub"]
	claims_scopes = ["profile"]
}

resource "boundary_account_jwt" "foo" {
	name           = "test"
	description    = "%s"
	subject		   = "%s"
	issuer		   = "%s"
	auth_method_id = boundary_auth_method_jwt.foo.id
}`
