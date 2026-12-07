package github

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strconv"

	"github.com/google/go-github/v88/github"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var actionsOrganizationPolicyRepositorySelectors = []string{"repository_name", "repository_id", "repository_property"}

func actionsOrganizationPolicyRepositoryPropertySchema(description string) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Optional:    true,
		ConfigMode:  schema.SchemaConfigModeAttr,
		Description: description,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"name": {
					Type:        schema.TypeString,
					Required:    true,
					Description: "The name of the repository property to target.",
				},
				"property_values": {
					Type:        schema.TypeList,
					Required:    true,
					Description: "The values to match for the repository property.",
					Elem:        &schema.Schema{Type: schema.TypeString},
				},
				"source": {
					Type:             schema.TypeString,
					Optional:         true,
					Default:          "custom",
					Description:      "The source of the repository property. Can be one of `custom` or `system`. Defaults to `custom`.",
					ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice([]string{"custom", "system"}, false)),
				},
			},
		},
	}
}

func resourceGithubActionsOrganizationPolicy() *schema.Resource {
	s := map[string]*schema.Schema{
		"repository_name": {
			Type:         schema.TypeList,
			Optional:     true,
			MaxItems:     1,
			ExactlyOneOf: actionsOrganizationPolicyRepositorySelectors,
			Description:  "Targets repositories that match the specified name patterns.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"include": {
						Type:        schema.TypeSet,
						Required:    true,
						Description: "Repository names or patterns to include. One of these patterns must match for the policy to apply. Also accepts `~ALL` to include all repositories.",
						Elem:        &schema.Schema{Type: schema.TypeString},
					},
					"exclude": {
						Type:        schema.TypeSet,
						Optional:    true,
						Description: "Repository names or patterns to exclude. The policy does not apply if any of these patterns match.",
						Elem:        &schema.Schema{Type: schema.TypeString},
					},
					"protected": {
						Type:        schema.TypeBool,
						Optional:    true,
						Default:     false,
						Description: "Whether renaming of target repositories is prevented.",
					},
				},
			},
		},
		"repository_id": {
			Type:         schema.TypeSet,
			Optional:     true,
			ExactlyOneOf: actionsOrganizationPolicyRepositorySelectors,
			Description:  "The IDs of the repositories that the policy applies to.",
			Elem:         &schema.Schema{Type: schema.TypeInt},
		},
		"repository_property": {
			Type:         schema.TypeList,
			Optional:     true,
			MaxItems:     1,
			ExactlyOneOf: actionsOrganizationPolicyRepositorySelectors,
			Description:  "Targets repositories by custom or system properties.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"include": actionsOrganizationPolicyRepositoryPropertySchema("The repository properties and values to include. All of these properties must match for the policy to apply."),
					"exclude": actionsOrganizationPolicyRepositoryPropertySchema("The repository properties and values to exclude. The policy does not apply if any of these properties match."),
				},
			},
		},
	}
	maps.Copy(s, actionsPolicyCommonSchema())

	return &schema.Resource{
		Description:   "Manages a GitHub Actions policy (workflow execution protection) for an organization. Actions policies restrict which events and actors can trigger workflows in the targeted repositories.\n\nYou must be an organization owner to use this resource.",
		CreateContext: resourceGithubActionsOrganizationPolicyCreate,
		ReadContext:   resourceGithubActionsOrganizationPolicyRead,
		UpdateContext: resourceGithubActionsOrganizationPolicyUpdate,
		DeleteContext: resourceGithubActionsOrganizationPolicyDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceGithubActionsOrganizationPolicyImport,
		},
		Schema: s,
	}
}

func resourceGithubActionsOrganizationPolicyCreate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	if err := checkOrganization(m); err != nil {
		return diag.FromErr(err)
	}
	meta := m.(*Owner)

	req := CreateActionsPolicyRequest{
		Name:        d.Get("name").(string),
		Enforcement: github.RulesetEnforcement(d.Get("enforcement").(string)),
		Conditions:  expandActionsOrganizationPolicyConditions(d, false),
		Rules:       expandActionsPolicyRules(d),
	}

	policy, _, err := createActionsPolicy(ctx, meta.v3client, actionsOrganizationPoliciesURL(meta.name), req)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(strconv.FormatInt(policy.ID, 10))

	return resourceGithubActionsOrganizationPolicyRead(ctx, d, m)
}

func resourceGithubActionsOrganizationPolicyRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	if err := checkOrganization(m); err != nil {
		return diag.FromErr(err)
	}
	meta := m.(*Owner)
	policyID, err := parseActionsOrganizationPolicyID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	policy, _, err := getActionsPolicy(ctx, meta.v3client, actionsOrganizationPoliciesURL(meta.name), policyID)
	if err != nil {
		if ghErr, ok := errors.AsType[*github.ErrorResponse](err); ok && ghErr.Response.StatusCode == http.StatusNotFound {
			tflog.Info(ctx, "Removing Actions policy from state because it no longer exists in GitHub", map[string]any{"policy_id": policyID})
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	if err := flattenActionsPolicyCommon(d, policy); err != nil {
		return diag.FromErr(err)
	}
	for k, v := range flattenActionsOrganizationPolicyRepositories(policy.Conditions) {
		if err := d.Set(k, v); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func resourceGithubActionsOrganizationPolicyUpdate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	if err := checkOrganization(m); err != nil {
		return diag.FromErr(err)
	}
	meta := m.(*Owner)
	policyID, err := parseActionsOrganizationPolicyID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	req := UpdateActionsPolicyRequest{
		Name:        new(d.Get("name").(string)),
		Enforcement: new(github.RulesetEnforcement(d.Get("enforcement").(string))),
		Conditions:  expandActionsOrganizationPolicyConditions(d, true),
		Rules:       expandActionsPolicyRules(d),
	}

	if _, _, err := updateActionsPolicy(ctx, meta.v3client, actionsOrganizationPoliciesURL(meta.name), policyID, req); err != nil {
		return diag.FromErr(err)
	}

	return resourceGithubActionsOrganizationPolicyRead(ctx, d, m)
}

func resourceGithubActionsOrganizationPolicyDelete(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	if err := checkOrganization(m); err != nil {
		return diag.FromErr(err)
	}
	meta := m.(*Owner)
	policyID, err := parseActionsOrganizationPolicyID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	if err := deleteActionsPolicy(ctx, meta.v3client, actionsOrganizationPoliciesURL(meta.name), policyID); err != nil {
		if ghErr, ok := errors.AsType[*github.ErrorResponse](err); ok && ghErr.Response.StatusCode == http.StatusNotFound {
			return nil
		}
		return diag.FromErr(err)
	}
	return nil
}

func resourceGithubActionsOrganizationPolicyImport(ctx context.Context, d *schema.ResourceData, m any) ([]*schema.ResourceData, error) {
	if _, err := parseActionsOrganizationPolicyID(d.Id()); err != nil {
		return nil, fmt.Errorf("invalid import ID %q, expected <policy_id>: %w", d.Id(), err)
	}
	return []*schema.ResourceData{d}, nil
}

func parseActionsOrganizationPolicyID(id string) (int64, error) {
	policyID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return 0, unconvertibleIdErr(id, err)
	}
	return policyID, nil
}

// expandActionsOrganizationPolicyConditions builds the repository selector and
// the workflow_path condition of an organization policy.
func expandActionsOrganizationPolicyConditions(d *schema.ResourceData, isUpdate bool) *ActionsPolicyConditions {
	conditions := &ActionsPolicyConditions{WorkflowPath: expandActionsPolicyWorkflowPath(d, isUpdate)}

	if v := d.Get("repository_name").([]any); len(v) != 0 && v[0] != nil {
		rn := v[0].(map[string]any)
		conditions.RepositoryName = &github.RepositoryRulesetRepositoryNamesConditionParameters{
			Include:   expandStringList(rn["include"].(*schema.Set).List()),
			Exclude:   expandStringList(rn["exclude"].(*schema.Set).List()),
			Protected: new(rn["protected"].(bool)),
		}
	}

	if v, ok := d.GetOk("repository_id"); ok {
		ids := []int64{}
		for _, id := range v.(*schema.Set).List() {
			ids = append(ids, int64(id.(int)))
		}
		conditions.RepositoryID = &github.RepositoryRulesetRepositoryIDsConditionParameters{RepositoryIDs: ids}
	}

	if v := d.Get("repository_property").([]any); len(v) != 0 && v[0] != nil {
		conditions.RepositoryProperty = expandRepositoryPropertyConditions(v)
	}

	return conditions
}

// flattenActionsOrganizationPolicyRepositories returns the value of every
// repository selector field, so that the selectors the policy does not use are
// cleared from state.
func flattenActionsOrganizationPolicyRepositories(conditions *ActionsPolicyConditions) map[string]any {
	values := map[string]any{
		"repository_name":     nil,
		"repository_id":       nil,
		"repository_property": nil,
	}
	if conditions == nil {
		return values
	}

	if rn := conditions.RepositoryName; rn != nil {
		values["repository_name"] = []any{map[string]any{
			"include":   flattenStringList(rn.Include),
			"exclude":   flattenStringList(rn.Exclude),
			"protected": rn.GetProtected(),
		}}
	}

	if ri := conditions.RepositoryID; ri != nil {
		ids := make([]any, 0, len(ri.RepositoryIDs))
		for _, id := range ri.RepositoryIDs {
			ids = append(ids, int(id))
		}
		values["repository_id"] = ids
	}

	if rp := conditions.RepositoryProperty; rp != nil {
		values["repository_property"] = []any{map[string]any{
			"include": flattenRulesetRepositoryPropertyTargetParameters(rp.Include),
			"exclude": flattenRulesetRepositoryPropertyTargetParameters(rp.Exclude),
		}}
	}

	return values
}
