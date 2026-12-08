---
id: TASK-008.02
title: Remove the branch cleanup cap and clarify help
status: Done
assignee:
  - Codex
created_date: '2026-12-08T15:10:00Z'
updated_date: '2026-12-08T15:26:00Z'
labels: []
dependencies: []
references:
  - internal/commands/cleanup_apply.go
  - internal/commands/branches.go
  - internal/git/cleanup.go
documentation:
  - docs/command-guide.md
  - docs/releases/v0.4.0-beta.2.md
modified_files:
  - internal/commands/cleanup_bulk_test.go
  - internal/git/cleanup.go
  - internal/git/branches.go
  - internal/commands/cleanup_apply.go
  - internal/commands/branches.go
  - internal/git/cleanup_test.go
  - internal/commands/capabilities.go
  - internal/commands/capabilities_test.go
  - README.md
  - docs/command-guide.md
  - docs/design.md
  - docs/roadmap.md
  - skills/gha/SKILL.md
  - .groma/systems/gha/containers/gha-cli/components/branch-commands.md
parent_task_id: TASK-008
type: enhancement
ordinal: 73000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Large repositories should be able to inspect and clean up all eligible branches in one operation. Users should be able to find the date cutoff and distinguish read-only and apply behavior directly in CLI help.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bulk cleanup considers every local branch, including inventories over 100; explicitly named cleanup can also exceed 100 branches.
- [x] #2 Read-only cleanup accepts --all to review every local branch and rejects combining it with an explicit --limit. Ordinary review defaults to 30 and accepts positive limits above 100. Date filtering and existing cleanup checks apply throughout.
- [x] #3 Both help screens clearly show --before YYYY-MM-DD and --all with examples. The guide, README, roadmap, capability inventory, agent guidance and architecture describe how full review and apply work.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Roadmap is mapped and all documentation is current
- [x] #2 CI passes, test coverage is 94.51%+
- [x] #3 No `--confirm` arguments - the default call executes, `--dry-run` is the alternative
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Add regression coverage for more than 100 local branches in bulk preview, explicitly named apply, and read-only review. Enumerate all local ref names in Git, then reuse the existing per-branch cleanup planner and revalidation. Retain caller-controlled review bounds and update help examples, capability notes, command guide, README, design, roadmap, bundled agent guidance, and Groma records. Rebuild and verify text, JSON, and local quality checks.

Expose --all on read-only cleanup too. Resolve it using the same complete local name snapshot as bulk apply, reject an explicitly supplied --limit, and verify both help screens and documentation.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented and verified locally in 0ab7da7 and 087a4b0 on feat/uncap-branch-cleanup. Both review and apply now support --all without a numeric branch ceiling. Read-only review defaults to 30 and rejects an explicit --limit combined with --all.

Regression tests exercised 103 local branches, review and apply date filters, explicit names and normal safety checks. The rebuilt binary reviewed 106 local branches with --all, and both help screens display --before YYYY-MM-DD and examples. Documentation and Groma updated. make check passed with lint and race tests at 95.1% coverage. Committed architecture check passed. Hosted CI remains pending publication.

Build and Test and CodeQL passed on PR #49 at 6e220bdc2305703bfaf586740d518c7c1a2366ea. The PR merged as 4b7c6c672d76b1543a0bd0060ba080e12060b2ec and Go CI passed on the default branch.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Removed the 100-branch cleanup ceiling and made --all available in both review and apply. Read-only review defaults to 30 and accepts either --all or an explicit positive --limit. Help and documentation explain the date cutoff and show examples. Lint, race tests, architecture checks and hosted CI passed, with 95.1% local coverage.
<!-- SECTION:FINAL_SUMMARY:END -->
