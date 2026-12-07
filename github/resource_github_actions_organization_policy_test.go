package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestParseActionsOrganizationPolicyID(t *testing.T) {
	id, err := parseActionsOrganizationPolicyID("42")
	if err != nil {
		t.Fatal(err)
	}
	if id != 42 {
		t.Errorf("got %d, want 42", id)
	}

	if _, err := parseActionsOrganizationPolicyID("abc"); err == nil {
		t.Error("expected error for non-numeric policy ID")
	}
}

func TestExpandActionsOrganizationPolicyConditions(t *testing.T) {
	s := resourceGithubActionsOrganizationPolicy().Schema

	for _, tc := range []struct {
		name     string
		raw      map[string]any
		isUpdate bool
		want     string
	}{
		{
			name: "repository_name on create",
			raw: map[string]any{
				"repository_name": []any{map[string]any{"include": []any{"some-repo"}}},
			},
			want: `{"repository_name":{"include":["some-repo"],"exclude":[],"protected":false}}`,
		},
		{
			name: "repository_name on update resets the workflow targeting",
			raw: map[string]any{
				"repository_name": []any{map[string]any{"include": []any{"~ALL"}, "exclude": []any{"other-repo"}, "protected": true}},
			},
			isUpdate: true,
			want:     `{"repository_name":{"include":["~ALL"],"exclude":["other-repo"],"protected":true},"workflow_path":{"include":["~ALL"],"exclude":[]}}`,
		},
		{
			name: "repository_id with workflow_path",
			raw: map[string]any{
				"repository_id": []any{7},
				"workflow_path": []any{map[string]any{"include": []any{".github/workflows/a.yml"}}},
			},
			want: `{"repository_id":{"repository_ids":[7]},"workflow_path":{"include":[".github/workflows/a.yml"],"exclude":[]}}`,
		},
		{
			name: "repository_property",
			raw: map[string]any{
				"repository_property": []any{map[string]any{
					"include": []any{map[string]any{"name": "allow_prt", "property_values": []any{"true"}}},
				}},
			},
			want: `{"repository_property":{"include":[{"name":"allow_prt","property_values":["true"],"source":"custom"}],"exclude":[]}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, s, tc.raw)

			got, err := json.Marshal(expandActionsOrganizationPolicyConditions(d, tc.isUpdate))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}

func TestActionsOrganizationPolicySchemaValidation(t *testing.T) {
	r := resourceGithubActionsOrganizationPolicy()
	if err := r.InternalValidate(nil, true); err != nil {
		t.Fatal(err)
	}
}

// TestActionsOrganizationPolicyCRUD runs the resource functions against a mock
// of the Actions policies API.
func TestActionsOrganizationPolicyCRUD(t *testing.T) {
	const (
		collection = "/orgs/some-org/actions/policies"
		item       = collection + "/42"
	)
	versionHeader := map[string]string{"X-GitHub-Api-Version": actionsPolicyAPIVersion}

	created := `{"id":42,"name":"allow-prt","target":"actions","source_type":"Organization","source":"some-org","enforcement":"active","conditions":{"repository_name":{"include":["some-repo"],"exclude":[]}},"rules":[{"type":"restrict_action_events","parameters":{"allowed_events":["pull_request_target","push"]}}]}`
	updated := `{"id":42,"name":"allow-prt","target":"actions","source_type":"Organization","source":"some-org","enforcement":"disabled","conditions":{"repository_id":{"repository_ids":[7]},"workflow_path":{"include":["~ALL"],"exclude":[]}},"rules":[]}`

	ts := githubApiMock([]*mockResponse{
		{
			ExpectedUri:     collection,
			ExpectedMethod:  http.MethodPost,
			ExpectedHeaders: versionHeader,
			ExpectedBody:    []byte(`{"name":"allow-prt","enforcement":"active","conditions":{"repository_name":{"include":["some-repo"],"exclude":[],"protected":false}},"rules":[{"type":"restrict_action_events","parameters":{"allowed_events":["pull_request_target","push"]}}]}` + "\n"),
			StatusCode:      http.StatusCreated,
			ResponseBody:    created,
		},
		{ExpectedUri: item, ExpectedMethod: http.MethodGet, ExpectedHeaders: versionHeader, StatusCode: http.StatusOK, ResponseBody: created},
		{
			ExpectedUri:     item,
			ExpectedMethod:  http.MethodPut,
			ExpectedHeaders: versionHeader,
			ExpectedBody:    []byte(`{"name":"allow-prt","enforcement":"disabled","conditions":{"repository_id":{"repository_ids":[7]},"workflow_path":{"include":["~ALL"],"exclude":[]}},"rules":[]}` + "\n"),
			StatusCode:      http.StatusOK,
			ResponseBody:    updated,
		},
		{ExpectedUri: item, ExpectedMethod: http.MethodGet, ExpectedHeaders: versionHeader, StatusCode: http.StatusOK, ResponseBody: updated},
		{ExpectedUri: item, ExpectedMethod: http.MethodDelete, ExpectedHeaders: versionHeader, StatusCode: http.StatusNoContent},
		{ExpectedUri: item, ExpectedMethod: http.MethodGet, StatusCode: http.StatusNotFound, ResponseBody: `{"message":"Not Found"}`},
	})
	defer ts.Close()

	meta := &Owner{name: "some-org", IsOrganization: true, v3client: mustCreateTestGitHubClient(t, ts.URL+"/")}
	r := resourceGithubActionsOrganizationPolicy()

	d := schema.TestResourceDataRaw(t, r.Schema, map[string]any{
		"name":            "allow-prt",
		"enforcement":     "active",
		"repository_name": []any{map[string]any{"include": []any{"some-repo"}}},
		"allowed_events":  []any{"pull_request_target", "push"},
	})
	if diags := r.CreateContext(t.Context(), d, meta); diags.HasError() {
		t.Fatalf("create: %v", diags)
	}
	if d.Id() != "42" {
		t.Errorf("id = %q, want 42", d.Id())
	}
	if got := d.Get("repository_name.0.include").(*schema.Set); got.Len() != 1 || !got.Contains("some-repo") {
		t.Errorf("repository_name.0.include = %v", got.List())
	}
	if got := d.Get("allowed_events").(*schema.Set); got.Len() != 2 {
		t.Errorf("allowed_events = %v", got.List())
	}

	d = schema.TestResourceDataRaw(t, r.Schema, map[string]any{
		"name":          "allow-prt",
		"enforcement":   "disabled",
		"repository_id": []any{7},
	})
	d.SetId("42")
	if diags := r.UpdateContext(t.Context(), d, meta); diags.HasError() {
		t.Fatalf("update: %v", diags)
	}
	if got := d.Get("repository_id").(*schema.Set); got.Len() != 1 || !got.Contains(7) {
		t.Errorf("repository_id = %v", got.List())
	}
	if got := d.Get("repository_name").([]any); len(got) != 0 {
		t.Errorf("repository_name = %v, want empty", got)
	}
	if got := d.Get("workflow_path").([]any); len(got) != 0 {
		t.Errorf("workflow_path = %v, want empty for ~ALL", got)
	}

	if diags := r.DeleteContext(t.Context(), d, meta); diags.HasError() {
		t.Fatalf("delete: %v", diags)
	}

	if diags := r.ReadContext(t.Context(), d, meta); diags.HasError() {
		t.Fatalf("read of a deleted policy: %v", diags)
	}
	if d.Id() != "" {
		t.Errorf("id = %q, want the resource removed from state", d.Id())
	}
}

func TestAccGithubActionsOrganizationPolicy(t *testing.T) {
	t.Run("creates, updates and imports an organization Actions policy", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		repoName := fmt.Sprintf("%srepo-act-policy-%s", testResourcePrefix, randomID)
		policyName := fmt.Sprintf("%spolicy-%s", testResourcePrefix, randomID)

		config := `
resource "github_repository" "test" {
	name       = "%s"
	visibility = "public"
}

resource "github_actions_organization_policy" "test" {
	name        = "%s"
	enforcement = "active"

	repository_name {
		include = [github_repository.test.name]
	}

	allowed_events = [%s]
}
`
		resourceName := "github_actions_organization_policy.test"

		resource.Test(t, resource.TestCase{
			PreCheck:          func() { skipUnlessHasOrgs(t) },
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{
					Config: fmt.Sprintf(config, repoName, policyName, `"pull_request", "pull_request_target"`),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enforcement"), knownvalue.StringExact("active")),
						statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("allowed_events"), knownvalue.SetExact([]knownvalue.Check{
							knownvalue.StringExact("pull_request"),
							knownvalue.StringExact("pull_request_target"),
						})),
						statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("repository_name").AtSliceIndex(0).AtMapKey("include"), knownvalue.SetExact([]knownvalue.Check{
							knownvalue.StringExact(repoName),
						})),
					},
				},
				{
					Config: fmt.Sprintf(config, repoName, policyName, `"pull_request_target"`),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("allowed_events"), knownvalue.SetExact([]knownvalue.Check{
							knownvalue.StringExact("pull_request_target"),
						})),
					},
				},
				{
					ResourceName:      resourceName,
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})
}
