---
page_title: "github_actions_organization_policy (Resource) - GitHub"
description: |-
  Manages a GitHub Actions policy for an organization
---

# github_actions_organization_policy (Resource)

This resource allows you to manage a GitHub Actions policy (workflow execution protection) for an organization. Actions policies restrict which events and actors can trigger workflows in the targeted repositories, optionally scoped to specific workflow files. You must be an organization owner to use this resource.

GitHub blocks `pull_request_target` in public repositories that no event policy applies to. To allow it in some repositories, target them with a policy that lists `pull_request_target` in `allowed_events`.

## Example Usage

```terraform
# Allow pull_request_target, next to the usual events, in two repositories.
resource "github_actions_organization_policy" "example" {
  name        = "allow-pull-request-target"
  enforcement = "active"

  repository_name {
    include = ["my-repository", "my-other-repository"]
  }

  allowed_events = ["push", "pull_request", "pull_request_target", "schedule", "workflow_dispatch"]
}
```

```terraform
# Only let the triage workflow run on pull_request_target, in the repositories
# that set the `allow_pull_request_target` custom property to `true`.
resource "github_actions_organization_policy" "example" {
  name        = "triage-on-pull-request-target"
  enforcement = "active"

  repository_property {
    include = [{
      name            = "allow_pull_request_target"
      property_values = ["true"]
    }]
  }

  workflow_path {
    include = [".github/workflows/triage.yml"]
  }

  allowed_events = ["pull_request_target"]
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) The name of the policy.
- `enforcement` - (Required) The enforcement level of the policy. Can be one of `disabled`, `active`, or `evaluate`. `evaluate` is only available with GitHub Enterprise.
- `repository_name` - (Optional) Targets repositories that match the specified name patterns. See [Repository Name](#repository-name) below for details.
- `repository_id` - (Optional) The IDs of the repositories that the policy applies to.
- `repository_property` - (Optional) Targets repositories by custom or system properties. See [Repository Property](#repository-property) below for details.
- `workflow_path` - (Optional) Restrict the policy to matching workflow files. If omitted, the policy applies to all workflows. See [Workflow Path](#workflow-path) below for details.
- `allowed_events` - (Optional) The events that are allowed to trigger matching workflows, for example `pull_request` or `pull_request_target`. This is an allowlist, so list every event that the matching workflows need.
- `allowed_actor` - (Optional) The actors that are allowed to trigger matching workflows. Can be specified multiple times. See [Allowed Actor](#allowed-actor) below for details.

~> Exactly one of `repository_name`, `repository_id` and `repository_property` must be set.

### Repository Name

- `include` - (Required) Repository names or patterns to include. One of these patterns must match for the policy to apply. Also accepts `~ALL` to include all repositories.
- `exclude` - (Optional) Repository names or patterns to exclude. The policy does not apply if any of these patterns match.
- `protected` - (Optional) Whether renaming of target repositories is prevented. Defaults to `false`.

### Repository Property

- `include` - (Optional) The repository properties and values to include. All of these properties must match for the policy to apply. See [Property](#property) below for details.
- `exclude` - (Optional) The repository properties and values to exclude. The policy does not apply if any of these properties match. See [Property](#property) below for details.

#### Property

- `name` - (Required) The name of the repository property to target.
- `property_values` - (Required) The values to match for the repository property.
- `source` - (Optional) The source of the repository property. Can be one of `custom` or `system`. Defaults to `custom`.

### Workflow Path

- `include` - (Optional) Workflow file paths or glob patterns to include. An empty list includes all workflows not matched by `exclude`.
- `exclude` - (Optional) Workflow file paths or glob patterns to exclude.

### Allowed Actor

- `id` - (Required) The ID of the actor.
- `type` - (Required) The type of the actor. Can be one of `User`, `Bot`, `Team`, `BusinessTeam`, `EnterpriseTeam`, `IntegrationInstallation`, `App`, or `RepositoryRole`.

## Attributes Reference

- `policy_id` - The ID of the policy.

## Import

This resource can be imported using the policy ID:

```shell
terraform import github_actions_organization_policy.example 123
```
