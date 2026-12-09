// Copyright IBM Corp. 2020, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"net/http"
	"strings"

	"github.com/hashicorp/boundary-sdk/api"
	"github.com/hashicorp/boundary-sdk/api/credentials"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	credentialEntraUsernamePasswordUsernameKey     = "username"
	credentialEntraUsernamePasswordPasswordKey     = "password"
	credentialEntraUsernamePasswordPasswordHmacKey = "password_hmac"
	credentialEntraUsernamePasswordCredentialType  = "entra_username_password"
)

func resourceCredentialEntraUsernamePassword() *schema.Resource {
	return &schema.Resource{
		Description: "The Entra username/password credential resource allows you to configure a credential using an Entra username and password.",

		CreateContext: resourceCredentialEntraUsernamePasswordCreate,
		ReadContext:   resourceCredentialEntraUsernamePasswordRead,
		UpdateContext: resourceCredentialEntraUsernamePasswordUpdate,
		DeleteContext: resourceCredentialEntraUsernamePasswordDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			IDKey: {
				Description: "The ID of this Entra username/password credential.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			NameKey: {
				Description: "The name of this Entra username/password credential. Defaults to the resource name.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			DescriptionKey: {
				Description: "The description of this Entra username/password credential.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			credentialStoreIdKey: {
				Description: "The credential store in which to save this Entra username/password credential.",
				Type:        schema.TypeString,
				ForceNew:    true,
				Required:    true,
			},
			credentialEntraUsernamePasswordUsernameKey: {
				Description: "The opaque Entra username. Do not include the AzureAD\\ prefix.",
				Type:        schema.TypeString,
				Required:    true,
				ValidateDiagFunc: func(in interface{}, _ cty.Path) diag.Diagnostics {
					username := in.(string)
					if strings.HasPrefix(strings.ToLower(username), "azuread\\") {
						return diag.Errorf("username must not start with AzureAD\\")
					}
					return nil
				},
			},
			credentialEntraUsernamePasswordPasswordKey: {
				Description: "The password for this Entra username/password credential.",
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
			},
			credentialEntraUsernamePasswordPasswordHmacKey: {
				Description: "The password HMAC.",
				Type:        schema.TypeString,
				Computed:    true,
			},
		},
	}
}

func setFromCredentialEntraUsernamePasswordResponseMap(d *schema.ResourceData, raw map[string]interface{}, fromRead bool) error {
	if err := d.Set(NameKey, raw[NameKey]); err != nil {
		return err
	}
	if err := d.Set(DescriptionKey, raw[DescriptionKey]); err != nil {
		return err
	}
	if err := d.Set(credentialStoreIdKey, raw[credentialStoreIdKey]); err != nil {
		return err
	}

	if attrsVal, ok := raw["attributes"]; ok {
		attrs := attrsVal.(map[string]interface{})
		if err := d.Set(credentialEntraUsernamePasswordUsernameKey, attrs[credentialEntraUsernamePasswordUsernameKey]); err != nil {
			return err
		}

		statePasswordHmac := d.Get(credentialEntraUsernamePasswordPasswordHmacKey)
		boundaryPasswordHmac := attrs[credentialEntraUsernamePasswordPasswordHmacKey].(string)
		if statePasswordHmac.(string) != boundaryPasswordHmac && fromRead {
			if err := d.Set(credentialEntraUsernamePasswordPasswordKey, "(changed in Boundary)"); err != nil {
				return err
			}
		}
		if err := d.Set(credentialEntraUsernamePasswordPasswordHmacKey, boundaryPasswordHmac); err != nil {
			return err
		}
	}

	d.SetId(raw["id"].(string))
	return nil
}

func resourceCredentialEntraUsernamePasswordCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	md := meta.(*metaData)

	var opts []credentials.Option
	if v, ok := d.GetOk(NameKey); ok {
		opts = append(opts, credentials.WithName(v.(string)))
	}
	if v, ok := d.GetOk(DescriptionKey); ok {
		opts = append(opts, credentials.WithDescription(v.(string)))
	}
	if v, ok := d.GetOk(credentialEntraUsernamePasswordUsernameKey); ok {
		opts = append(opts, credentials.WithEntraUsernamePasswordCredentialUsername(v.(string)))
	}
	if v, ok := d.GetOk(credentialEntraUsernamePasswordPasswordKey); ok {
		opts = append(opts, credentials.WithEntraUsernamePasswordCredentialPassword(v.(string)))
	}

	credentialStoreId, ok := d.GetOk(credentialStoreIdKey)
	if !ok {
		return diag.Errorf("credential store id is unset")
	}

	client := credentials.NewClient(md.client)
	cr, err := client.Create(ctx, credentialEntraUsernamePasswordCredentialType, credentialStoreId.(string), opts...)
	if err != nil {
		return diag.Errorf("error creating credential: %v", err)
	}
	if cr == nil {
		return diag.Errorf("nil credential after create")
	}

	if err := setFromCredentialEntraUsernamePasswordResponseMap(d, cr.GetResponse().Map, false); err != nil {
		return diag.Errorf("error generating credential from response map: %v", err)
	}
	return nil
}

func resourceCredentialEntraUsernamePasswordRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	md := meta.(*metaData)
	client := credentials.NewClient(md.client)

	cr, err := client.Read(ctx, d.Id())
	if err != nil {
		if apiErr := api.AsServerError(err); apiErr != nil && apiErr.Response().StatusCode() == http.StatusNotFound {
			d.SetId("")
			return nil
		}
		return diag.Errorf("error reading credential: %v", err)
	}
	if cr == nil {
		return diag.Errorf("credential nil after read")
	}

	if err := setFromCredentialEntraUsernamePasswordResponseMap(d, cr.GetResponse().Map, true); err != nil {
		return diag.Errorf("error generating credential from response map: %v", err)
	}
	return nil
}

func resourceCredentialEntraUsernamePasswordUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	md := meta.(*metaData)
	client := credentials.NewClient(md.client)

	var opts []credentials.Option
	if d.HasChange(NameKey) {
		opts = append(opts, credentials.DefaultName())
		if v, ok := d.GetOk(NameKey); ok {
			opts = append(opts, credentials.WithName(v.(string)))
		}
	}
	if d.HasChange(DescriptionKey) {
		opts = append(opts, credentials.DefaultDescription())
		if v, ok := d.GetOk(DescriptionKey); ok {
			opts = append(opts, credentials.WithDescription(v.(string)))
		}
	}
	if d.HasChange(credentialEntraUsernamePasswordUsernameKey) {
		if v, ok := d.GetOk(credentialEntraUsernamePasswordUsernameKey); ok {
			opts = append(opts, credentials.WithEntraUsernamePasswordCredentialUsername(v.(string)))
		}
	}
	if d.HasChange(credentialEntraUsernamePasswordPasswordKey) {
		if v, ok := d.GetOk(credentialEntraUsernamePasswordPasswordKey); ok {
			opts = append(opts, credentials.WithEntraUsernamePasswordCredentialPassword(v.(string)))
		}
	}

	if len(opts) > 0 {
		opts = append(opts, credentials.WithAutomaticVersioning(true))
		cr, err := client.Update(ctx, d.Id(), 0, opts...)
		if err != nil {
			return diag.Errorf("error updating credential: %v", err)
		}
		if cr == nil {
			return diag.Errorf("credential nil after update")
		}
		if err := setFromCredentialEntraUsernamePasswordResponseMap(d, cr.GetResponse().Map, false); err != nil {
			return diag.Errorf("error generating credential from response map: %v", err)
		}
	}
	return nil
}

func resourceCredentialEntraUsernamePasswordDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	md := meta.(*metaData)
	client := credentials.NewClient(md.client)

	_, err := client.Delete(ctx, d.Id())
	if err != nil {
		return diag.Errorf("error deleting credential: %v", err)
	}
	return nil
}
