---
id: TASK-014
title: Explain retained branches in cleanup reports
status: Done
assignee:
  - Codex
created_date: '2026-10-25T13:55:00Z'
updated_date: '2026-12-28T16:39:01Z'
field_updated_at:
  status: '2026-12-28T16:39:01.441Z'
  assignee: '2026-12-28T16:12:00.305Z'
  labels: '2026-12-28T15:01:24.773Z'
  content: '2026-12-28T16:39:01.441Z'
labels:
  - roadmap
  - next
dependencies: []
references:
  - docs/roadmap.md
  - internal/branch/cleanup.go
  - internal/commands/cleanup_apply.go
  - https://github.com/Raithlin/gha/pull/53
modified_files:
  - internal/commands/cleanup_evidence_test.go
  - pkg/model/cleanup.go
  - pkg/model/model.go
  - internal/git/cleanup_report.go
  - internal/git/cleanup.go
  - internal/branch/cleanup.go
  - internal/branch/cleanup_report.go
  - internal/output/review.go
  - internal/output/cleanup.go
  - internal/commands/cleanup_apply.go
  - docs/command-guide.md
  - .groma/systems/gha/containers/gha-cli/components/branch-service.md
  - .groma/systems/gha/containers/gha-cli/components/branch-inspection.md
  - internal/git/cleanup_test.go
  - internal/branch/cleanup_test.go
  - internal/output/cleanup_test.go
  - docs/roadmap.md
priority: high
type: enhancement
ordinal: 42000
workflow_history:
  - at: '2026-12-28T16:12:00Z'
    from: To Do
    status: In Progress
  - at: '2026-12-28T16:20:09Z'
    checked: {ac: [1, 2, 3, 4], dod: [1]}
  - at: '2026-12-28T16:39:01Z'
    from: In Progress
    status: Done
    checked: {dod: [2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Make it possible to see why a branch or linked worktree was retained and what to inspect next from the cleanup report. Apply the evidence from the bulk cleanup exercise to the CLI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Report the reason a branch or worktree was retained, the supporting evidence and its freshness or availability, and an actionable next step in readable text and JSON.
- [x] #2 Distinguish an older tip contained in a merged PR, identical heads under different branch names, reused names with multiple historical PRs, known unmerged or local-only commits, and missing or ambiguous evidence.
- [x] #3 Explain tracked, untracked and ignored worktree content that blocks removal. An explicit force preview identifies the branches, paths, commits and files at risk where evidence is available.
- [x] #4 Cover the cases in regression tests for cleanup review and dry-run reporting while preserving existing deletion eligibility and confirmation safeguards.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Roadmap is mapped and current
- [x] #2 CI passes, test coverage is 95%+
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Add read-only Git and PR evidence to the existing review and dry-run reports. Keep deletion classification separate from reporting and verify both output formats and safety outcomes.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
User requirement from real bulk cleanup (2026-10-29): the dashboard must explain each retained branch in plain language, show supporting merge and local-history evidence with freshness or uncertainty, identify local-only commits and worktree files that would be discarded, and offer the appropriate next action. Examples include an older tip already contained in a merged PR, another branch name at an identical merged PR head, multiple historical PRs with one exact match, and ignored build artifacts blocking worktree removal. Distinguish missing evidence from known unmerged work. Named force must present the exact branches and paths affected and obtain informed approval before writes. The terminal cleanup report should also provide enough context to understand why deletion did not happen without requiring manual investigation.

Implemented on feature/retained-cleanup-reporting from updated master 5f45f34. Review and apply dry-run show additive local and PR history, actionable guidance and bounded worktree paths. Alternate and ambiguous PR evidence remains advisory. make check passed lint and the race suite at 95.1% coverage. A rebuilt CLI was checked in terminal and JSON on a disposable linked checkout. Pinned Groma architecture-check passed on a temporary committed snapshot. Hosted CI is pending publication.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Cleanup review and apply previews explain retained branches and worktrees in terminal and JSON output, including bounded Git and PR comparisons, worktree contents and next actions. Existing deletion and confirmation safeguards still apply. Build and Test passed on implementation head 1eab20d0a57a37cbcde67457962237a621f1263f (https://github.com/Raithlin/gha/actions/runs/52338652493/job/161875936829). PR #53 includes a captioned video walkthrough.
<!-- SECTION:FINAL_SUMMARY:END -->
