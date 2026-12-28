---
id: TASK-014
title: Explain retained branches in cleanup reports
status: To Do
assignee: []
created_date: '2026-10-25T13:55:00Z'
updated_date: '2026-12-28T15:01:39Z'
field_updated_at:
  labels: '2026-12-28T15:01:24.773Z'
  content: '2026-12-28T15:01:39.988Z'
labels:
  - roadmap
  - next
dependencies: []
references:
  - docs/roadmap.md
  - internal/branch/cleanup.go
  - internal/commands/cleanup_apply.go
priority: high
type: enhancement
ordinal: 42000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Make it possible to see why a branch or linked worktree was retained and what to inspect next from the cleanup report. Apply the evidence from the bulk cleanup exercise to the CLI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Report the reason a branch or worktree was retained, the supporting evidence and its freshness or availability, and an actionable next step in readable text and JSON.
- [ ] #2 Distinguish an older tip contained in a merged PR, identical heads under different branch names, reused names with multiple historical PRs, known unmerged or local-only commits, and missing or ambiguous evidence.
- [ ] #3 Explain tracked, untracked and ignored worktree content that blocks removal. An explicit force preview identifies the branches, paths, commits and files at risk where evidence is available.
- [ ] #4 Cover the cases in regression tests for cleanup review and dry-run reporting while preserving existing deletion eligibility and confirmation safeguards.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Roadmap is mapped and current
- [ ] #2 CI passes, test coverage is 95%+
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
User requirement from real bulk cleanup (2026-10-29): the dashboard must explain each retained branch in plain language, show supporting merge and local-history evidence with freshness or uncertainty, identify local-only commits and worktree files that would be discarded, and offer the appropriate next action. Examples include an older tip already contained in a merged PR, another branch name at an identical merged PR head, multiple historical PRs with one exact match, and ignored build artifacts blocking worktree removal. Distinguish missing evidence from known unmerged work. Named force must present the exact branches and paths affected and obtain informed approval before writes. The terminal cleanup report should also provide enough context to understand why deletion did not happen without requiring manual investigation.
<!-- SECTION:NOTES:END -->
