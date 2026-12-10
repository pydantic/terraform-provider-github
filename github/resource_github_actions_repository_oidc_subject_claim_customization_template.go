package github

import (
	"context"
	"errors"

	"github.com/google/go-github/v88/github"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplate() *schema.Resource {
	return &schema.Resource{
		Create: resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplateCreateOrUpdate,
		Read:   resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplateRead,
		Update: resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplateCreateOrUpdate,
		Delete: resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplateDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"repository": {
				Type:             schema.TypeString,
				Required:         true,
				Description:      "The name of the repository.",
				ValidateDiagFunc: validation.ToDiagFunc(validation.StringLenBetween(1, 100)),
			},
			"use_default": {
				Type:        schema.TypeBool,
				Required:    true,
				Description: "Whether to use the default template or not. If 'true', 'include_claim_keys' must not be set.",
			},
			"include_claim_keys": {
				Type:        schema.TypeList,
				Optional:    true,
				MinItems:    1,
				Description: "A list of OpenID Connect claims.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			// Not in the upstream provider yet:
			// https://github.com/integrations/terraform-provider-github/issues/3548
			"use_immutable_subject": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "Whether the subject claim uses the immutable format, which has the owner and repository IDs ('repo:OWNER@OWNER_ID/REPO@REPO_ID:...'). If unset, the repository keeps its current format.",
			},
			"sub_claim_prefix": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The prefix of the subject claim that GitHub issues for this repository.",
			},
		},
	}
}

func resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplateCreateOrUpdate(d *schema.ResourceData, meta any) error {
	client := meta.(*Owner).v3client

	repository := d.Get("repository").(string)
	owner := meta.(*Owner).name

	useDefault := d.Get("use_default").(bool)
	includeClaimKeys, hasClaimKeys := d.GetOk("include_claim_keys")

	if useDefault && hasClaimKeys {
		return errors.New("include_claim_keys cannot be set when use_default is true")
	}

	customOIDCSubjectClaimTemplate := &repoOIDCSubjectClaimCustomTemplate{
		UseDefault: &useDefault,
	}

	// GetOk cannot tell an explicit 'false' from an unset value, and an
	// explicit 'false' must reach the API to opt the repository out again.
	if v, ok := d.GetOkExists("use_immutable_subject"); ok { //nolint:staticcheck // SA1019 // We sometimes need to use GetOkExists for booleans
		customOIDCSubjectClaimTemplate.UseImmutableSubject = new(v.(bool))
	}

	if includeClaimKeys != nil {

		includeClaimKeysVal := includeClaimKeys.([]any)

		claimsStr := make([]string, len(includeClaimKeysVal))

		for i, v := range includeClaimKeysVal {
			claimsStr[i] = v.(string)
		}

		customOIDCSubjectClaimTemplate.IncludeClaimKeys = claimsStr
	}

	ctx := context.Background()
	_, err := setRepoOIDCSubjectClaimCustomTemplate(ctx, client, owner, repository, customOIDCSubjectClaimTemplate)
	if err != nil {
		return err
	}

	d.SetId(repository)
	return resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplateRead(d, meta)
}

func resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplateRead(d *schema.ResourceData, meta any) error {
	client := meta.(*Owner).v3client

	repository := d.Id()
	owner := meta.(*Owner).name

	ctx := context.Background()
	template, _, err := getRepoOIDCSubjectClaimCustomTemplate(ctx, client, owner, repository)
	if err != nil {
		return deleteResourceOn404AndSwallow304OtherwiseReturnError(err, d, "actions repository oidc subject claim customization template (%s, %s)", owner, repository)
	}

	if err = d.Set("repository", repository); err != nil {
		return err
	}
	if err = d.Set("use_default", template.UseDefault); err != nil {
		return err
	}
	if err = d.Set("include_claim_keys", template.IncludeClaimKeys); err != nil {
		return err
	}
	if err = d.Set("use_immutable_subject", template.usesImmutableSubject()); err != nil {
		return err
	}
	if err = d.Set("sub_claim_prefix", template.SubClaimPrefix); err != nil {
		return err
	}

	return nil
}

func resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplateDelete(d *schema.ResourceData, meta any) error {
	// Reset the repository to use the default claims
	// https://docs.github.com/en/actions/deployment/security-hardening-your-deployments/about-security-hardening-with-openid-connect#using-the-default-subject-claims
	//
	// This leaves the subject format ('use_immutable_subject') as it is: changing
	// it back would break every trust policy that matches the immutable subject.
	client := meta.(*Owner).v3client

	repository := d.Get("repository").(string)
	owner := meta.(*Owner).name

	customOIDCSubjectClaimTemplate := &github.OIDCSubjectClaimCustomTemplate{
		UseDefault: new(true),
	}

	ctx := context.Background()
	_, err := client.Actions.SetRepoOIDCSubjectClaimCustomTemplate(ctx, owner, repository, customOIDCSubjectClaimTemplate)
	if err != nil {
		return err
	}

	return nil
}
