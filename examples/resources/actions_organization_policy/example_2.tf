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
