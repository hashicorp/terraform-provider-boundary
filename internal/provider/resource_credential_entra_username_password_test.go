// Copyright IBM Corp. 2020, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/boundary-sdk/api/credentials"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

const (
	entraUsernamePasswordCredResc     = "boundary_credential_entra_username_password.example"
	entraUsernamePasswordCredName     = "entra-user"
	entraUsernamePasswordCredDesc     = "Entra username password credential"
	entraUsernamePasswordCredUsername = "jane.doe@contoso.onmicrosoft.com"
	entraUsernamePasswordCredPassword = "default_password"
)

func entraUsernamePasswordCredResource(name, description, username, password string) string {
	return fmt.Sprintf(`
resource "boundary_credential_store_static" "example" {
	name        = "static store name"
	description = "static store description"
	scope_id    = boundary_scope.proj1.id
	depends_on  = [boundary_role.proj1_admin]
}

resource "boundary_credential_entra_username_password" "example" {
	name                = "%s"
	description         = "%s"
	credential_store_id = boundary_credential_store_static.example.id
	username            = "%s"
	password            = "%s"
}`, name, description, username, password)
}

func TestAccCredentialEntraUsernamePassword(t *testing.T) {
	cfg, err := loadTestConfig()
	require.NoError(t, err)
	suffix := id.UniqueId()
	url := cfg.BoundaryAddr

	initial := entraUsernamePasswordCredResource(entraUsernamePasswordCredName, entraUsernamePasswordCredDesc, entraUsernamePasswordCredUsername, entraUsernamePasswordCredPassword)
	updated := entraUsernamePasswordCredResource(entraUsernamePasswordCredName+"_updated", entraUsernamePasswordCredDesc+"_updated", "john.doe@contoso.onmicrosoft.com", entraUsernamePasswordCredPassword+"_updated")

	var provider *schema.Provider
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories(&provider),
		CheckDestroy:      testAccCheckCredentialResourceDestroy(t, provider, entraUsernamePasswordCredentialType),
		Steps: []resource.TestStep{
			{
				PlanOnly: true,
				Config:   testConfig(url, fooOrg(suffix), firstProjectFoo, entraUsernamePasswordCredResource(entraUsernamePasswordCredName, entraUsernamePasswordCredDesc, "AzureAD\\\\jane.doe@contoso.com", entraUsernamePasswordCredPassword)),
				ExpectError: regexp.MustCompile(
					"(?i)username must not start with AzureAD",
				),
			},
			{
				PlanOnly: true,
				Config:   testConfig(url, fooOrg(suffix), firstProjectFoo, entraUsernamePasswordCredResource(entraUsernamePasswordCredName, entraUsernamePasswordCredDesc, "azuread\\\\jane.doe@contoso.com", entraUsernamePasswordCredPassword)),
				ExpectError: regexp.MustCompile(
					"(?i)username must not start with AzureAD",
				),
			},
			{
				Config: testConfig(url, fooOrg(suffix), firstProjectFoo, initial),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(entraUsernamePasswordCredResc, NameKey, entraUsernamePasswordCredName),
					resource.TestCheckResourceAttr(entraUsernamePasswordCredResc, DescriptionKey, entraUsernamePasswordCredDesc),
					resource.TestCheckResourceAttr(entraUsernamePasswordCredResc, credentialEntraUsernamePasswordUsernameKey, entraUsernamePasswordCredUsername),
					resource.TestCheckResourceAttr(entraUsernamePasswordCredResc, credentialEntraUsernamePasswordPasswordKey, entraUsernamePasswordCredPassword),
					testAccCheckCredentialStoreEntraUsernamePasswordHmac(),
					testAccCheckCredentialResourceExists(provider, entraUsernamePasswordCredResc),
				),
			},
			importStep(entraUsernamePasswordCredResc, credentialEntraUsernamePasswordPasswordKey),
			{
				Config: testConfig(url, fooOrg(suffix), firstProjectFoo, updated),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(entraUsernamePasswordCredResc, NameKey, entraUsernamePasswordCredName+"_updated"),
					resource.TestCheckResourceAttr(entraUsernamePasswordCredResc, DescriptionKey, entraUsernamePasswordCredDesc+"_updated"),
					resource.TestCheckResourceAttr(entraUsernamePasswordCredResc, credentialEntraUsernamePasswordUsernameKey, "john.doe@contoso.onmicrosoft.com"),
					resource.TestCheckResourceAttr(entraUsernamePasswordCredResc, credentialEntraUsernamePasswordPasswordKey, entraUsernamePasswordCredPassword+"_updated"),
					testAccCheckCredentialStoreEntraUsernamePasswordHmac(),
					testAccCheckCredentialResourceExists(provider, entraUsernamePasswordCredResc),
				),
			},
			importStep(entraUsernamePasswordCredResc, credentialEntraUsernamePasswordPasswordKey),
			{
				PlanOnly: true,
				Config:   testConfig(url, fooOrg(suffix), firstProjectFoo, updated),
			},
			{
				PreConfig:          func() { entraUsernamePasswordCredExternalUpdate(t, provider) },
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				Config:             testConfig(url, fooOrg(suffix), firstProjectFoo, updated),
			},
		},
	})
}

func TestValidateCredentialEntraUsernamePasswordUsername(t *testing.T) {
	resourceSchema := resourceCredentialEntraUsernamePassword().Schema[credentialEntraUsernamePasswordUsernameKey]
	for _, username := range []string{"AzureAD\\jane.doe@contoso.com", "azuread\\jane.doe@contoso.com"} {
		t.Run(username, func(t *testing.T) {
			errs := resourceSchema.ValidateDiagFunc(username, nil)
			if len(errs) == 0 {
				t.Fatalf("expected validation error for %q", username)
			}
		})
	}
}

func entraUsernamePasswordCredExternalUpdate(t *testing.T, testProvider *schema.Provider) {
	md := testProvider.Meta().(*metaData)
	c := credentials.NewClient(md.client)

	opts := []credentials.Option{
		credentials.WithEntraUsernamePasswordCredentialPassword("externally_updated_password"),
		credentials.WithAutomaticVersioning(true),
	}
	if credentialId == "" {
		t.Fatal("credential id must be set before testing an external update")
	}
	_, err := c.Update(context.Background(), credentialId, 0, opts...)
	if err != nil {
		t.Fatal(fmt.Errorf("got an error externally updating credential %q: %w", credentialId, err))
	}
}

var credentialId string

func testAccCheckCredentialStoreEntraUsernamePasswordHmac() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[entraUsernamePasswordCredResc]
		if !ok {
			return fmt.Errorf("not found: %s", entraUsernamePasswordCredResc)
		}
		credentialId = rs.Primary.ID
		computed := rs.Primary.Attributes[credentialEntraUsernamePasswordPasswordHmacKey]
		if len(computed) != 43 {
			return fmt.Errorf("computed password hmac not the expected length of 43 characters. hmac: %q", computed)
		}
		return nil
	}
}
