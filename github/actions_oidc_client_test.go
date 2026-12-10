package github

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestRepoOIDCSubjectClaimCustomTemplateUsesImmutableSubject(t *testing.T) {
	for _, tc := range []struct {
		name     string
		template repoOIDCSubjectClaimCustomTemplate
		want     bool
	}{
		{name: "empty", template: repoOIDCSubjectClaimCustomTemplate{}, want: false},
		{
			name:     "classic",
			template: repoOIDCSubjectClaimCustomTemplate{UseImmutableSubject: new(false), SubClaimPrefix: new("repo:some-org/some-repo")},
			want:     false,
		},
		{
			name:     "opted in",
			template: repoOIDCSubjectClaimCustomTemplate{UseImmutableSubject: new(true), SubClaimPrefix: new("repo:some-org@1/some-repo@2")},
			want:     true,
		},
		{
			name:     "immutable by default, where GitHub reports false",
			template: repoOIDCSubjectClaimCustomTemplate{UseImmutableSubject: new(false), SubClaimPrefix: new("repo:some-org@1/some-repo@2")},
			want:     true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.template.usesImmutableSubject(); got != tc.want {
				t.Errorf("got %t, want %t", got, tc.want)
			}
		})
	}
}

// Runs the resource against a mock of the API, to check the request bodies.
func TestGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplate_immutableSubject(t *testing.T) {
	const uri = "/repos/some-org/some-repo/actions/oidc/customization/sub"

	classic := `{"use_default":true,"use_immutable_subject":false,"sub_claim_prefix":"repo:some-org/some-repo"}`
	immutable := `{"use_default":true,"use_immutable_subject":true,"sub_claim_prefix":"repo:some-org@1/some-repo@2"}`

	ts := githubApiMock([]*mockResponse{
		// Unset: the request leaves the format alone.
		{ExpectedUri: uri, ExpectedMethod: http.MethodPut, ExpectedBody: []byte(`{"use_default":true}` + "\n"), StatusCode: http.StatusCreated, ResponseBody: `{}`},
		{ExpectedUri: uri, ExpectedMethod: http.MethodGet, StatusCode: http.StatusOK, ResponseBody: classic},
		// Opt in.
		{ExpectedUri: uri, ExpectedMethod: http.MethodPut, ExpectedBody: []byte(`{"use_default":true,"use_immutable_subject":true}` + "\n"), StatusCode: http.StatusCreated, ResponseBody: `{}`},
		{ExpectedUri: uri, ExpectedMethod: http.MethodGet, StatusCode: http.StatusOK, ResponseBody: immutable},
		// Opt out: an explicit false reaches the API.
		{ExpectedUri: uri, ExpectedMethod: http.MethodPut, ExpectedBody: []byte(`{"use_default":true,"use_immutable_subject":false}` + "\n"), StatusCode: http.StatusCreated, ResponseBody: `{}`},
		{ExpectedUri: uri, ExpectedMethod: http.MethodGet, StatusCode: http.StatusOK, ResponseBody: classic},
		// Delete: resets the template, not the format.
		{ExpectedUri: uri, ExpectedMethod: http.MethodPut, ExpectedBody: []byte(`{"use_default":true}` + "\n"), StatusCode: http.StatusCreated, ResponseBody: `{}`},
	})
	defer ts.Close()

	meta := &Owner{name: "some-org", IsOrganization: true, v3client: mustCreateTestGitHubClient(t, ts.URL+"/")}
	r := resourceGithubActionsRepositoryOIDCSubjectClaimCustomizationTemplate()

	for _, step := range []struct {
		raw           map[string]any
		wantImmutable bool
		wantPrefix    string
	}{
		{raw: map[string]any{"repository": "some-repo", "use_default": true}, wantPrefix: "repo:some-org/some-repo"},
		{raw: map[string]any{"repository": "some-repo", "use_default": true, "use_immutable_subject": true}, wantImmutable: true, wantPrefix: "repo:some-org@1/some-repo@2"},
		{raw: map[string]any{"repository": "some-repo", "use_default": true, "use_immutable_subject": false}, wantPrefix: "repo:some-org/some-repo"},
	} {
		d := schema.TestResourceDataRaw(t, r.Schema, step.raw)
		if err := r.Create(d, meta); err != nil {
			t.Fatalf("create %v: %v", step.raw, err)
		}
		if got := d.Get("use_immutable_subject").(bool); got != step.wantImmutable {
			t.Errorf("%v: use_immutable_subject = %t, want %t", step.raw, got, step.wantImmutable)
		}
		if got := d.Get("sub_claim_prefix").(string); got != step.wantPrefix {
			t.Errorf("%v: sub_claim_prefix = %q, want %q", step.raw, got, step.wantPrefix)
		}
	}

	d := schema.TestResourceDataRaw(t, r.Schema, map[string]any{"repository": "some-repo", "use_default": true, "use_immutable_subject": true})
	d.SetId("some-repo")
	if err := r.Delete(d, meta); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
