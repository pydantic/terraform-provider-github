// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file of
// https://github.com/google/go-github.

package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v88/github"
)

// This file is a port of github/actions_policies.go from go-github v93. The
// provider is pinned to go-github v88, which has no Actions policies client.
// Remove it and use `client.Actions.*Policy` once go-github is at v93 or later.

// actionsPolicyAPIVersion is the REST API version the Actions policies endpoints need.
const actionsPolicyAPIVersion = "2026-03-10"

// ActionsPolicyRuleType represents a GitHub Actions policy rule type.
type ActionsPolicyRuleType string

// GitHub Actions policy rule types.
const (
	ActionsPolicyRuleTypeRestrictActionsActors ActionsPolicyRuleType = "restrict_actions_actors"
	ActionsPolicyRuleTypeRestrictActionEvents  ActionsPolicyRuleType = "restrict_action_events"
)

// ActionsPolicyActorType represents the type of an actor allowed to trigger Actions workflows.
type ActionsPolicyActorType string

// GitHub Actions policy actor types.
const (
	ActionsPolicyActorTypeUser                    ActionsPolicyActorType = "User"
	ActionsPolicyActorTypeBot                     ActionsPolicyActorType = "Bot"
	ActionsPolicyActorTypeTeam                    ActionsPolicyActorType = "Team"
	ActionsPolicyActorTypeBusinessTeam            ActionsPolicyActorType = "BusinessTeam"
	ActionsPolicyActorTypeEnterpriseTeam          ActionsPolicyActorType = "EnterpriseTeam"
	ActionsPolicyActorTypeIntegrationInstallation ActionsPolicyActorType = "IntegrationInstallation"
	ActionsPolicyActorTypeApp                     ActionsPolicyActorType = "App"
	ActionsPolicyActorTypeRepositoryRole          ActionsPolicyActorType = "RepositoryRole"
)

// ActionsPolicy represents a GitHub Actions policy.
//
// GitHub API docs: https://docs.github.com/rest/actions/policies?apiVersion=2026-03-10
type ActionsPolicy struct {
	ID          int64                     `json:"id"`
	Name        string                    `json:"name"`
	Target      string                    `json:"target"`
	SourceType  github.RulesetSourceType  `json:"source_type"`
	Source      string                    `json:"source"`
	Enforcement github.RulesetEnforcement `json:"enforcement"`
	Conditions  *ActionsPolicyConditions  `json:"conditions,omitempty"`
	Rules       []*ActionsPolicyRule      `json:"rules,omitzero"`
	NodeID      *string                   `json:"node_id,omitempty"`
}

// CreateActionsPolicyRequest represents a request to create a GitHub Actions policy.
type CreateActionsPolicyRequest struct {
	Name        string                    `json:"name"`
	Enforcement github.RulesetEnforcement `json:"enforcement"`
	Conditions  *ActionsPolicyConditions  `json:"conditions,omitempty"`
	Rules       []*ActionsPolicyRule      `json:"rules,omitzero"`
}

// UpdateActionsPolicyRequest represents a request to update a GitHub Actions policy.
type UpdateActionsPolicyRequest struct {
	Name        *string                    `json:"name,omitempty"`
	Enforcement *github.RulesetEnforcement `json:"enforcement,omitempty"`
	Conditions  *ActionsPolicyConditions   `json:"conditions,omitempty"`
	Rules       []*ActionsPolicyRule       `json:"rules,omitzero"`
}

// ActionsPolicyConditions represents the conditions object in an Actions policy.
// Organization policies use one repository selector and an optional workflow path selector.
// Repository policies only use the workflow path selector.
type ActionsPolicyConditions struct {
	RepositoryID       *github.RepositoryRulesetRepositoryIDsConditionParameters      `json:"repository_id,omitempty"`
	RepositoryName     *github.RepositoryRulesetRepositoryNamesConditionParameters    `json:"repository_name,omitempty"`
	RepositoryProperty *github.RepositoryRulesetRepositoryPropertyConditionParameters `json:"repository_property,omitempty"`
	WorkflowPath       *ActionsPolicyWorkflowPathConditionParameters                  `json:"workflow_path,omitempty"`
}

// ActionsPolicyWorkflowPathConditionParameters represents a workflow_path condition in an Actions policy.
type ActionsPolicyWorkflowPathConditionParameters struct {
	Include []string `json:"include"`
	Exclude []string `json:"exclude"`
}

// ActionsPolicyRule represents a rule in an Actions policy.
type ActionsPolicyRule struct {
	Type       ActionsPolicyRuleType        `json:"type"`
	Parameters *ActionsPolicyRuleParameters `json:"parameters,omitempty"`
}

// ActionsPolicyRuleParameters represents the parameters for an Actions policy rule.
// AllowedActors is used by restrict_actions_actors; AllowedEvents is used by restrict_action_events.
type ActionsPolicyRuleParameters struct {
	AllowedActors []*ActionsPolicyActor `json:"allowed_actors,omitzero"`
	AllowedEvents []string              `json:"allowed_events,omitzero"`
}

// ActionsPolicyActor represents an actor authorized to trigger Actions workflows.
type ActionsPolicyActor struct {
	ID   int64                  `json:"id"`
	Type ActionsPolicyActorType `json:"type"`
}

func actionsOrganizationPoliciesURL(org string) string {
	return fmt.Sprintf("orgs/%v/actions/policies", org)
}

func actionsRepositoryPoliciesURL(owner, repo string) string {
	return fmt.Sprintf("repos/%v/%v/actions/policies", owner, repo)
}

// createActionsPolicy creates an Actions policy in the collection at u.
func createActionsPolicy(ctx context.Context, client *github.Client, u string, body CreateActionsPolicyRequest) (*ActionsPolicy, *github.Response, error) {
	return doActionsPolicyRequest(ctx, client, "POST", u, body)
}

// getActionsPolicy gets the Actions policy with the given ID from the collection at u.
func getActionsPolicy(ctx context.Context, client *github.Client, u string, policyID int64) (*ActionsPolicy, *github.Response, error) {
	return doActionsPolicyRequest(ctx, client, "GET", fmt.Sprintf("%v/%v", u, policyID), nil)
}

// updateActionsPolicy updates the Actions policy with the given ID in the collection at u.
func updateActionsPolicy(ctx context.Context, client *github.Client, u string, policyID int64, body UpdateActionsPolicyRequest) (*ActionsPolicy, *github.Response, error) {
	return doActionsPolicyRequest(ctx, client, "PUT", fmt.Sprintf("%v/%v", u, policyID), body)
}

// deleteActionsPolicy deletes the Actions policy with the given ID from the collection at u.
func deleteActionsPolicy(ctx context.Context, client *github.Client, u string, policyID int64) error {
	req, err := client.NewRequest(ctx, "DELETE", fmt.Sprintf("%v/%v", u, policyID), nil, github.WithVersion(actionsPolicyAPIVersion))
	if err != nil {
		return err
	}
	_, err = client.Do(req, nil)
	return err
}

func doActionsPolicyRequest(ctx context.Context, client *github.Client, method, u string, body any) (*ActionsPolicy, *github.Response, error) {
	req, err := client.NewRequest(ctx, method, u, body, github.WithVersion(actionsPolicyAPIVersion))
	if err != nil {
		return nil, nil, err
	}

	var policy *ActionsPolicy
	resp, err := client.Do(req, &policy)
	if err != nil {
		return nil, resp, err
	}

	return policy, resp, nil
}
