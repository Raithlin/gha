---
id: TASK-012.01
title: Implement safety-checked PR completion
status: Done
assignee:
  - Codex
created_date: '2026-12-03T20:39:00Z'
updated_date: '2026-12-03T22:09:00Z'
labels: []
dependencies: []
references:
  - docs/roadmap.md
  - internal/commands/pr.go
  - internal/github/client.go
modified_files:
  - .groma/systems/gha/containers/gha-cli/components/github-provider.md
  - .groma/systems/gha/containers/gha-cli/components/output-pr-worktree.md
  - .groma/systems/gha/containers/gha-cli/components/pr-worktree.md
  - .groma/systems/gha/containers/gha-cli/components/pull-request-commands.md
  - .groma/systems/gha/containers/gha-cli/components/review-service.md
  - docs/command-guide.md
  - docs/roadmap.md
  - internal/commands/capabilities.go
  - internal/commands/capabilities_test.go
  - internal/commands/pr.go
  - internal/git/pr_worktree.go
  - internal/git/worktrees.go
  - internal/github/client.go
  - internal/commands/pr_complete.go
  - internal/commands/pr_complete_test.go
  - internal/github/pr_completion.go
  - internal/github/pr_completion_test.go
  - internal/output/pr_completion.go
  - internal/output/pr_completion_test.go
  - internal/review/pr_completion.go
  - internal/review/pr_completion_test.go
  - pkg/model/pr_completion.go
parent_task_id: TASK-012
type: feature
ordinal: 71000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Carry the reviewed head through immediate merge readiness, preview and explicit apply, then optionally retire an explicit linked worktree with safe cleanup-only recovery.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Explicit target, expected head, merge method and apply authorization with read-only preview
- [x] #2 Fresh policy evidence, SHA-conditioned immediate merge and ambiguous-response reconciliation
- [x] #3 Separate outcomes and revalidated retirement with cleanup-only recovery
- [x] #4 Mocked provider and Git fixture tests, documented CLI and make check
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Roadmap is mapped and all documentation is current
- [ ] #2 CI passes, test coverage is 94.51%+
- [x] #3 No `--confirm` arguments - the default call executes, `--dry-run` is the alternative
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Write command-level tests with a mocked GitHub API and linked Git worktree. Wire explicit preview/apply and cleanup-only input through fresh PR identity, GitHub merge readiness and effective branch rules. Submit a SHA-conditioned merge, reconcile uncertain responses and reuse local retirement with fresh verification. Document the contract and run make check before local commits.

Address both PR #47 review findings. Require the reviewed base, check it before and after submission, and report observed merge lifecycle separately from the submission acknowledgment. Add retargeting and ambiguous-response regressions.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified with real local Git fixtures and mocked GitHub responses. Cases cover preview without Git index updates, exact SHA submission, a changed head between preview and execution, unavailable policy, queue and method restrictions, required conversations, ambiguous merge reconciliation, and a dirty worktree kept then removed by cleanup-only. The command follows the established convention: execution is the default and --dry-run previews. The reviewed targets and SHA condition still gate writes. Hosted CI was outside the local stop point.

PR #47 review follow-up: require --base, verify the exact expected destination immediately before the submission and afterward even for merge-only runs, and separate submission acknowledgment from observed lifecycle. Mocked regressions cover retargeting at both boundaries and an ambiguous submission followed by a matching observed merge. make check passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Delivered the immediate GitHub PR completion workflow with fresh policy preflight, provider-side conditioning on the reviewed SHA, ambiguous-response reconciliation, and cleanup-only recovery that retains the local branch. Default execution and --dry-run follow the established GHA command convention. Publication, PR creation and live merge remain separate actions.
<!-- SECTION:FINAL_SUMMARY:END -->
