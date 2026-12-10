package github

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v88/github"
)

// The provider is pinned to go-github v88, whose OIDCSubjectClaimCustomTemplate
// has neither `use_immutable_subject` nor `sub_claim_prefix`. go-github has both
// from v89. Remove this file and use
// `client.Actions.{Get,Set}RepoOIDCSubjectClaimCustomTemplate` once go-github is
// at v89 or later.
//
// Upstream feature request:
// https://github.com/integrations/terraform-provider-github/issues/3548

// repoOIDCSubjectClaimCustomTemplate is the OIDC subject claim customization
// template of a repository.
//
// GitHub API docs: https://docs.github.com/rest/actions/oidc#get-the-customization-template-for-an-oidc-subject-claim-for-a-repository
type repoOIDCSubjectClaimCustomTemplate struct {
	UseDefault          *bool    `json:"use_default,omitempty"`
	IncludeClaimKeys    []string `json:"include_claim_keys,omitempty"`
	UseImmutableSubject *bool    `json:"use_immutable_subject,omitempty"`
	// SubClaimPrefix is read-only: GitHub ignores it in a PUT request.
	SubClaimPrefix *string `json:"sub_claim_prefix,omitempty"`
}

// usesImmutableSubject reports whether the `sub` claim of the repository has
// the owner and repository IDs.
//
// GitHub returns `use_immutable_subject: false` for a repository that has the
// immutable format by default (one created after the format became the
// default), so the prefix that GitHub reports also counts. An immutable prefix
// is `repo:OWNER@OWNER_ID/REPO@REPO_ID`, and neither an owner name nor a
// repository name can contain `@`.
func (t *repoOIDCSubjectClaimCustomTemplate) usesImmutableSubject() bool {
	return t.UseImmutableSubject != nil && *t.UseImmutableSubject ||
		t.SubClaimPrefix != nil && strings.Contains(*t.SubClaimPrefix, "@")
}

func repoOIDCSubjectClaimCustomTemplateURL(owner, repo string) string {
	return fmt.Sprintf("repos/%v/%v/actions/oidc/customization/sub", owner, repo)
}

// getRepoOIDCSubjectClaimCustomTemplate gets the OIDC subject claim customization template of a repository.
func getRepoOIDCSubjectClaimCustomTemplate(ctx context.Context, client *github.Client, owner, repo string) (*repoOIDCSubjectClaimCustomTemplate, *github.Response, error) {
	req, err := client.NewRequest(ctx, "GET", repoOIDCSubjectClaimCustomTemplateURL(owner, repo), nil)
	if err != nil {
		return nil, nil, err
	}

	var template *repoOIDCSubjectClaimCustomTemplate
	resp, err := client.Do(req, &template)
	if err != nil {
		return nil, resp, err
	}

	return template, resp, nil
}

// setRepoOIDCSubjectClaimCustomTemplate sets the OIDC subject claim customization template of a repository.
func setRepoOIDCSubjectClaimCustomTemplate(ctx context.Context, client *github.Client, owner, repo string, template *repoOIDCSubjectClaimCustomTemplate) (*github.Response, error) {
	req, err := client.NewRequest(ctx, "PUT", repoOIDCSubjectClaimCustomTemplateURL(owner, repo), template)
	if err != nil {
		return nil, err
	}

	return client.Do(req, nil)
}
