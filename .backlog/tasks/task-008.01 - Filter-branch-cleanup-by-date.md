---
id: TASK-008.01
title: Filter branch cleanup by date
status: Done
assignee:
  - Codex
created_date: '2026-12-08T14:42:00Z'
updated_date: '2026-12-08T15:04:00Z'
labels: []
dependencies: []
references:
  - internal/commands/branches.go
  - internal/commands/cleanup_apply.go
  - internal/git/cleanup.go
  - internal/branch/cleanup.go
documentation:
  - docs/command-guide.md
  - docs/releases/v0.4.0-beta.2.md
modified_files:
  - internal/commands/cleanup_date_test.go
  - pkg/model/cleanup.go
  - internal/git/branches.go
  - internal/git/cleanup.go
  - internal/branch/cleanup.go
  - internal/commands/branches.go
  - internal/commands/cleanup_apply.go
  - internal/commands/capabilities.go
  - docs/command-guide.md
  - docs/roadmap.md
  - internal/commands/capabilities_test.go
  - internal/git/cleanup_test.go
  - .groma/systems/gha/containers/gha-cli/components/branch-inspection.md
  - .groma/systems/gha/containers/gha-cli/components/branch-commands.md
  - .groma/systems/gha/containers/gha-cli/components/branch-service.md
parent_task_id: TASK-008
priority: high
type: enhancement
ordinal: 72000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cleaning up branches older than a chosen date currently requires listing refs with Git, filtering by tip commit date, and passing the resulting names to GHA. A native date cutoff would let users preview and clean up older branches in one workflow while retaining the existing cleanup checks.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Branch cleanup review and cleanup apply accept an optional date cutoff such as `--before 2026-06-08`. Bulk apply can combine it with `--all` and the existing explicit deletion targets.
- [x] #2 The cutoff selects branches whose tip commit's committer date is strictly earlier than the requested date. A branch on or after the cutoff is excluded. The date and time-zone semantics are documented.
- [x] #3 Dry-run and execution apply the same cutoff. Missing date evidence cannot make a branch eligible, and normal merge, worktree, and target checks still apply.
- [x] #4 An invalid cutoff fails with an actionable error before any mutation. A valid cutoff with no matches succeeds without changes. Omitting the cutoff preserves existing behavior.
- [x] #5 CLI help, the command guide, and the capability inventory describe the cutoff. Tests cover the cutoff boundary, invalid input, empty selection, and interaction with cleanup safeguards.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Roadmap is mapped and all documentation is current
- [x] #2 CI passes, test coverage is 94.51%+
- [x] #3 No `--confirm` arguments - the default call executes, `--dry-run` is the alternative
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add CLI regression tests with real Git commits around a local date boundary and fixture PR evidence for cleanup apply.
2. Validate --before YYYY-MM-DD up front. Per the user's clarification, compare the inspected local tip committer timestamp's calendar date in the timezone where GHA runs, and retain tips on or after the cutoff or with missing date evidence. Repeat during apply revalidation and preserve safety checks and selection bounds.
3. Document local timezone semantics in help, capabilities, command guide and roadmap. Build the binary, exercise text/JSON with TZ set, and run the local quality gate.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented in 441969b on feat/task-008.01-cleanup-before. Review and apply use the local tip's committer calendar date in the process timezone, including TZ overrides. The cutoff is exclusive and is checked again before writes. Dates on or after the cutoff and unreadable tip dates retain the branch and any linked worktree, including with force.

Verified with the rebuilt binary in text and JSON against Johannesburg and UTC, invalid-input smoke checks, and fixture-based apply tests. make check passed with lint, race-enabled tests, and 95.1% coverage. Architecture and coverage-report tests passed. make architecture-check passed on the implementation commit using the pinned Groma 0.7.7. Hosted CI remains pending on publication.

GitHub Build and Test and CodeQL succeeded on PR #48 at f220cfabe5a413775656cd1c988867f3fe097072. The PR was merged as f6b607c570fe206bd1ab1fc09693f235eaee7e21. Go CI passed on that default-branch commit.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added --before YYYY-MM-DD to cleanup review and apply. It compares the local tip's committer date in the GHA process timezone and retains branches with dates on or after the cutoff or missing date evidence. Dry-run, execution and revalidation use the same cutoff and existing safety checks. Local lint and race tests passed at 95.1% coverage, and hosted CI passed before and after PR #48 merged.
<!-- SECTION:FINAL_SUMMARY:END -->
