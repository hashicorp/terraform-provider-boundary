package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/boundary-sdk/api"
	"github.com/hashicorp/boundary-sdk/api/accounts"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	accountJwtIssuerKey  = "issuer"
	accountJwtSubjectKey = "subject"
)

func resourceAccountJwt() *schema.Resource {
	return &schema.Resource{
		Description: "The account resource allows you to configure a Boundary account.",

		CreateContext: resourceAccountJwtCreate,
		ReadContext:   resourceAccountJwtRead,
		UpdateContext: resourceAccountJwtUpdate,
		DeleteContext: resourceAccountJwtDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			IDKey: {
				Description: "The ID of the account.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			NameKey: {
				Description: "The account name. Defaults to the resource name.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			DescriptionKey: {
				Description: "The account description.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			AuthMethodIdKey: {
				Description: "The resource ID for the auth method.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			accountJwtIssuerKey: {
				Description: "The JWT issuer.",
				Type:        schema.TypeString,
				// JWT issuer is pulled from the auth method during
				// account creation
				Computed: true,
			},
			accountJwtSubjectKey: {
				Description: "The JWT subject.",
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
			},
		},
	}
}

func setFromAccountJwtResponseMap(d *schema.ResourceData, raw map[string]interface{}) {
	d.Set(NameKey, raw["name"])
	d.Set(DescriptionKey, raw["description"])
	d.Set(AuthMethodIdKey, raw["auth_method_id"])
	if attrsVal, ok := raw["attributes"]; ok {
		attrs := attrsVal.(map[string]interface{})
		d.Set(accountJwtIssuerKey, attrs["issuer"])
		d.Set(accountJwtSubjectKey, attrs["subject"])
	}
	d.SetId(raw["id"].(string))
}

func resourceAccountJwtCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	md := meta.(*metaData)

	var authMethodId string
	if authMethodIdVal, ok := d.GetOk(AuthMethodIdKey); ok {
		authMethodId = authMethodIdVal.(string)
	} else {
		return diag.Errorf("no auth method ID provided")
	}

	opts := []accounts.Option{}

	if s, ok := d.GetOk(accountJwtSubjectKey); ok {
		opts = append(opts, accounts.WithJwtAccountSubject(s.(string)))
	}

	if n, ok := d.GetOk(NameKey); ok {
		opts = append(opts, accounts.WithName(n.(string)))
	}

	if d, ok := d.GetOk(DescriptionKey); ok {
		opts = append(opts, accounts.WithDescription(d.(string)))
	}

	aClient := accounts.NewClient(md.client)

	acr, err := aClient.Create(ctx, authMethodId, opts...)
	if err != nil {
		return diag.Errorf("error creating account: %v", err)
	}
	if acr == nil {
		return diag.Errorf("nil account after create")
	}

	setFromAccountJwtResponseMap(d, acr.GetResponse().Map)

	return nil
}

func resourceAccountJwtRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	md := meta.(*metaData)
	aClient := accounts.NewClient(md.client)

	arr, err := aClient.Read(ctx, d.Id())
	if err != nil {
		if apiErr := api.AsServerError(err); apiErr != nil && apiErr.Response().StatusCode() == http.StatusNotFound {
			d.SetId("")
			return nil
		}
		return diag.Errorf("error reading account: %v", err)
	}
	if arr == nil {
		return diag.Errorf("account nil after read")
	}

	setFromAccountJwtResponseMap(d, arr.GetResponse().Map)

	return nil
}

func resourceAccountJwtUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	md := meta.(*metaData)
	aClient := accounts.NewClient(md.client)

	opts := []accounts.Option{}

	if d.HasChange(NameKey) {
		opts = append(opts, accounts.DefaultName())
		if n, ok := d.GetOk(NameKey); ok {
			opts = append(opts, accounts.WithName(n.(string)))
		}
	}

	if d.HasChange(DescriptionKey) {
		opts = append(opts, accounts.DefaultDescription())
		if d, ok := d.GetOk(DescriptionKey); ok {
			opts = append(opts, accounts.WithDescription(d.(string)))
		}
	}

	if d.HasChange(accountJwtSubjectKey) {
		opts = append(opts, accounts.DefaultJwtAccountSubject())
		if i, ok := d.GetOk(accountJwtSubjectKey); ok {
			opts = append(opts, accounts.WithJwtAccountSubject(i.(string)))
		}
	}

	if len(opts) > 0 {
		opts = append(opts, accounts.WithAutomaticVersioning(true))
		aur, err := aClient.Update(ctx, d.Id(), 0, opts...)
		if err != nil {
			return diag.Errorf("error updating account: %v", err)
		}

		setFromAccountJwtResponseMap(d, aur.GetResponse().Map)
	}

	return nil
}

func resourceAccountJwtDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	md := meta.(*metaData)
	aClient := accounts.NewClient(md.client)

	_, err := aClient.Delete(ctx, d.Id())
	if err != nil {
		return diag.Errorf("error deleting account: %v", err)
	}

	return nil
}
