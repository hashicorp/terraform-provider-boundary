package provider

import (
	"context"
	"math"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const (
	authmethodTypeJwt      = "jwt"
	authmethodJwtStateKey  = "state"
	authmethodJwtIssuerKey = "issuer"
	// OIDC discovery fields
	authmethodJwtOidcDiscoveryKey = "oidc_discovery"
	authmethodJwtIssuerCaPemKey   = "issuer_ca_pem"
	// JWKS Pairs fields
	authmethodJwtJwksPairsKey = "jwks_pairs"
	authmethodJwtJwksUrlKey   = "jwks_url"
	authmethodJwtJwksCaPemKey = "jwks_ca_pem"
	// JWKS json fields
	authmethodJwtJwksJsonKey          = "jwks_json"
	authmethodJwtJwksJsonHmacJwtKey   = "jwks_json_hmac"
	authmethodJwtSigningAlgorithmsKey = "signing_algorithms"
	// other fields
	authmethodJwtAllowedAudiencesKey = "allowed_audiences"
	authmethodJwtAccountClaimMapsKey = "account_claim_maps"
	authmethodJwtClockSkewLeewayKey  = "clock_skew_leeway"
	authmethodJwtExpirationLeewayKey = "expiration_leeway"
	authmethodJwtNotBeforeLeewayKey  = "not_before_leeway"
)

var (
	authmethodJwtKeyMaterialSources = []string{
		authmethodJwtOidcDiscoveryKey,
		authmethodJwtJwksPairsKey,
		authmethodJwtJwksJsonKey,
	}
	authmethodJwtValidStates = []string{"active-public", "active-private", "inactive"}
)

func resourceAuthMethodJwt() *schema.Resource {
	return &schema.Resource{
		Description: "The JWT auth method resource allows you to configure a Boundary auth_method_jwt.",

		CreateContext: resourceAuthMethodJwtCreate,
		ReadContext:   resourceAuthMethodJwtRead,
		UpdateContext: resourceAuthMethodJwtUpdate,
		DeleteContext: resourceAuthMethodJwtDelete,
		// A map to the `sub` key cannot be changed after the auth method is created, so
		// create trigger creating a new one if that key is modified in the incoming diff
		CustomizeDiff: customdiff.ForceNewIfChange(authmethodJwtAccountClaimMapsKey, resourceAuthMethodCheckSubClaimChanged),
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			IDKey: {
				Description: "The ID of the auth method.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			NameKey: {
				Description: "The auth method name. Defaults to the resource name.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			DescriptionKey: {
				Description: "The auth method description.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			ScopeIdKey: {
				Description: "The scope ID.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			TypeKey: {
				Description: "The type of auth method; hardcoded.",
				Type:        schema.TypeString,
				// Other authmethods don't have this set as Computed and that seems incorrect.
				// boundary_authmethod_jwt with type literally anything other than jwt doesn't make sense.
				Computed: true,
			},
			authmethodJwtIssuerKey: {
				Description: "The expected issuer (iss) claim value. This must match the iss claim in any JWT presented for authentication.",
				Type:        schema.TypeString,
				ForceNew:    true,
				Required:    true,
			},
			authmethodJwtStateKey: {
				// TODO: This will default to active public on creation and needs special handling on create to change state after creation (or update)
				// A change state API call needs to be made.
				Description: "The operational state of the auth method: inactive, active-private, or active-public. " +
					"If omitted on creation, the provider activates the method as active-public. " +
					"If omitted on update, the provider leaves the current state unchanged.",
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice(authmethodJwtValidStates, false),
			},
			authmethodJwtOidcDiscoveryKey: {
				Description:  "If present , Boundary fetches signing keys using OIDC discovery at the issuer URL. Only one of oidc_discovery, jwks_json, and, jwks_pairs may be used.",
				Type:         schema.TypeList,
				MaxItems:     1,
				Optional:     true,
				ExactlyOneOf: authmethodJwtKeyMaterialSources,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						authmethodJwtIssuerCaPemKey: {
							Description: "A PEM CA certificate used to verify the TLS connection when Boundary fetches the OIDC discovery document. Specifying this attribute also selects OIDC discovery as the key source.",
							Type:        schema.TypeString,
							Optional:    true,
						},
					},
				},
			},
			authmethodJwtJwksPairsKey: {
				Description:  "An ordered set of URLs from which to fetch signing keys from, optionally with a PEM CA certificate used to verify the TLS connection. Only one of oidc_discovery, jwks_json, and, jwks_pairs may be used.",
				Type:         schema.TypeList,
				Optional:     true,
				ExactlyOneOf: authmethodJwtKeyMaterialSources,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						authmethodJwtJwksUrlKey: {
							Description: "The URL to fetch signing keys from",
							Type:        schema.TypeString,
							Required:    true,
						},
						authmethodJwtJwksCaPemKey: {
							Description: "An optional PEM CA certificate used to verify the TLS connection for the corresponding URL.",
							Type:        schema.TypeString,
							Optional:    true,
						},
					},
				},
			},
			authmethodJwtJwksJsonKey: {
				Description:  "The JWKS containing the public key or keys used to verify JWT signatures.",
				Type:         schema.TypeString,
				ExactlyOneOf: authmethodJwtKeyMaterialSources,
				Optional:     true,
				Sensitive:    true,
			},
			authmethodJwtJwksJsonHmacJwtKey: {
				Description: "The HMAC of the JWKS JSON returned by the Boundary controller, which is used for comparison after initial setting of the value.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			authmethodJwtSigningAlgorithmsKey: {
				Description: "An optional set of allowed signing algorithms.",
				Type:        schema.TypeList,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Optional:    true,
			},
			authmethodJwtAllowedAudiencesKey: {
				Description: "An optional set of allowed `aud` claim values.",
				Type:        schema.TypeList,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Optional:    true,
			},
			authmethodJwtAccountClaimMapsKey: {
				Description: "Maps claims in the presented JWT to Boundary's standard account fields.",
				Type:        schema.TypeList,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Optional:    true,
			},
			authmethodJwtClockSkewLeewayKey: {
				Description:  "An optional amount of leeway when validating the iat and exp claims to account for clock skew between systems, in seconds. Set to 0 to disable",
				Type:         schema.TypeInt,
				ValidateFunc: validation.IntBetween(0, math.MaxInt32),
				Optional:     true,
			},
			authmethodJwtExpirationLeewayKey: {
				Description:  "An optional amount of leeway when validating the exp claim, in seconds. Set to 0 to disable.",
				Type:         schema.TypeInt,
				ValidateFunc: validation.IntBetween(0, math.MaxInt32),
				Optional:     true,
			},
			authmethodJwtNotBeforeLeewayKey: {
				Description:  "An optional amount of leeway when validating the nbf claim, in seconds. Set to 0 to disable.",
				Type:         schema.TypeInt,
				ValidateFunc: validation.IntBetween(0, math.MaxInt32),
				Optional:     true,
			},
		},
	}
}

func resourceAuthMethodJwtCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// notes
	// activate auth method after creation if state is not inactive
	return nil
}

func resourceAuthMethodJwtRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	return nil
}

func resourceAuthMethodJwtUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// notes
	// change auth method with change-state if it's different

	return nil
}

func resourceAuthMethodJwtDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	return nil
}

func resourceAuthMethodCheckSubClaimChanged(_ context.Context, oldValues, newValues, _ interface{}) bool {
	ns := newValues.([]string)
	os := oldValues.([]string)
	subKeyInString := func(e string) bool {
		return strings.HasSuffix(e, "=sub")
	}
	ni := slices.IndexFunc(ns, subKeyInString)
	oi := slices.IndexFunc(os, subKeyInString)
	switch {
	case ni == -1 || oi == -1:
		return ni != oi
	default:
		return ns[ni] != os[oi]
	}
}
