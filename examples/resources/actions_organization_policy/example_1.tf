# Allow pull_request_target, next to the usual events, in two repositories.
resource "github_actions_organization_policy" "example" {
  name        = "allow-pull-request-target"
  enforcement = "active"

  repository_name {
    include = ["my-repository", "my-other-repository"]
  }

  allowed_events = ["push", "pull_request", "pull_request_target", "schedule", "workflow_dispatch"]
}
