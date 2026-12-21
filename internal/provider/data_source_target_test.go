// Copyright IBM Corp. 2020, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

var targetPasswordRead = `
data "boundary_target" "target_foo" {
	depends_on = [ boundary_target.foo ]
	name = "test"
	scope_id = boundary_scope.proj1.id
}`

// Names chosen so an unanchored regex lookup would match more than one target:
// "test" is a prefix of "test-extra", and "t.st" as a regex also matches "test".
var targetOverlappingNames = `
resource "boundary_target" "extra" {
	name         = "test-extra"
	type         = "tcp"
	scope_id     = boundary_scope.proj1.id
	address      = "127.0.0.2"
	default_port = 22
	depends_on   = [boundary_role.proj1_admin]
}

resource "boundary_target" "dotted" {
	name         = "t.st"
	type         = "tcp"
	scope_id     = boundary_scope.proj1.id
	address      = "127.0.0.3"
	default_port = 22
	depends_on   = [boundary_role.proj1_admin]
}

data "boundary_target" "dotted" {
	depends_on = [ boundary_target.dotted, boundary_target.foo, boundary_target.extra ]
	name = "t.st"
	scope_id = boundary_scope.proj1.id
}`

func TestAccTargetReadExactName(t *testing.T) {
	cfg, err := loadTestConfig()
	require.NoError(t, err)
	suffix := id.UniqueId()
	url := cfg.BoundaryAddr

	var provider *schema.Provider
	resource.Test(t, resource.TestCase{
		IsUnitTest:        true,
		ProviderFactories: providerFactories(&provider),
		CheckDestroy:      testAccCheckTargetResourceDestroy(t, provider),
		Steps: []resource.TestStep{
			{
				Config: testConfig(url, fooOrg(suffix), firstProjectFoo, fooTargetWithIPAddress, targetOverlappingNames, targetPasswordRead),
				Check: resource.ComposeTestCheckFunc(
					// "test" must resolve to boundary_target.foo, not "test-extra" or "t.st".
					resource.TestCheckResourceAttrPair("data.boundary_target.target_foo", IDKey, "boundary_target.foo", IDKey),
					// "t.st" must resolve to itself, not "test".
					resource.TestCheckResourceAttrPair("data.boundary_target.dotted", IDKey, "boundary_target.dotted", IDKey),
				),
			},
		},
	})
}

func TestTargetNameEqualsFilter(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"plain", "test", "\"/item/name\" == `test`", false},
		{"regex metacharacters", "db.prod", "\"/item/name\" == `db.prod`", false},
		{"double quote", `a"b`, "\"/item/name\" == `a\"b`", false},
		{"backslash", `a\b`, "\"/item/name\" == `a\\b`", false},
		{"backtick", "a`b", "\"/item/name\" == \"a`b\"", false},
		{"backtick and double quote", "a`\"b", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := targetNameEqualsFilter(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestAccTargetRead(t *testing.T) {
	cfg, err := loadTestConfig()
	require.NoError(t, err)
	suffix := id.UniqueId()
	url := cfg.BoundaryAddr

	var provider *schema.Provider
	resource.Test(t, resource.TestCase{
		IsUnitTest:        true,
		ProviderFactories: providerFactories(&provider),
		CheckDestroy:      testAccCheckTargetResourceDestroy(t, provider),
		Steps: []resource.TestStep{
			{
				Config: testConfig(url, fooOrg(suffix), firstProjectFoo, fooTargetWithIPAddress, targetPasswordRead),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckTargetResourceExists(provider, "boundary_target.foo"),
					resource.TestCheckResourceAttrSet("data.boundary_target.target_foo", IDKey),
					resource.TestCheckResourceAttrSet("data.boundary_target.target_foo", NameKey),
					resource.TestCheckResourceAttr("data.boundary_target.target_foo", DescriptionKey, fooTargetDescription),
					resource.TestCheckResourceAttr("data.boundary_target.target_foo", TypeKey, "tcp"),
				),
			},
		},
	})
}
