---
type: C4 Component
title: Pull-request commands
status: stable
groma:
  id: pull-request-commands
  parent: gha-cli
  code:
    - scanner: go
      file: internal/commands/review.go
      symbol: newReviewCmd
    - scanner: go
      file: internal/commands/prs.go
    - scanner: go
      file: internal/commands/pr.go
    - scanner: go
      file: internal/commands/pr_complete.go
  group: Pull requests and reviews
  technology: Go; Cobra
description: Selects PR targets, runs review, creation and completion workflows, and renders outcomes.
---

prs performs bounded listings with filters and authenticated-user shortcuts. review inspects readiness, outstanding reviewers and risks. pr prepare and pr create combine provider preflight with bounded local source context. pr complete checks the explicit reviewed head and expected base before and after immediate merge submission. Dry run previews the merge and optional retirement. The command distinguishes a provider acknowledgment from an observed merge and delegates associated checkout retirement to the Git service after verifying the merged revision and destination.

## Relationships

| Source | Target | Description | Technology |
| --- | --- | --- | --- |
| [internal/commands/review.go](../../../../../../internal/commands/review.go) | [internal/git/repository.go](../../../../../../internal/git/repository.go) | Resolves PR repository | Go call |
| [internal/commands/review.go](../../../../../../internal/commands/review.go) | [internal/review/service.go](../../../../../../internal/review/service.go) | Requests review summary | Go service call |
| [internal/commands/pr.go](../../../../../../internal/commands/pr.go) | [internal/git/repository.go](../../../../../../internal/git/repository.go) | Drafts local changes | Go call; bounded Git reads |
| [internal/commands/pr.go](../../../../../../internal/commands/pr.go) | [internal/review/service.go](../../../../../../internal/review/service.go) | Prepares PR creation | Go service calls |
| [internal/commands/review.go](../../../../../../internal/commands/review.go) | [internal/output/review.go](../../../../../../internal/output/review.go) | Renders workflow result | Go output functions |
| [internal/commands/pr.go](../../../../../../internal/commands/pr.go) | [internal/output/review.go](../../../../../../internal/output/review.go) | Renders workflow result | Go output functions |
| [internal/commands/pr_complete.go](../../../../../../internal/commands/pr_complete.go) | [internal/review/pr_completion.go](../../../../../../internal/review/pr_completion.go) | Requests merge readiness and submission | Go service calls |
| [internal/commands/pr_complete.go](../../../../../../internal/commands/pr_complete.go) | [internal/git/pr_worktree.go](../../../../../../internal/git/pr_worktree.go) | Plans and revalidates retirement | Go worktree service calls |
| [internal/commands/pr_complete.go](../../../../../../internal/commands/pr_complete.go) | [internal/output/pr_completion.go](../../../../../../internal/output/pr_completion.go) | Renders completion outcomes | Go output renderer |
