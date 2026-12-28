---
id: TASK-033
title: Add branches-only bulk cleanup
status: In Progress
assignee:
  - Codex
created_date: '2026-12-28T16:56:29Z'
updated_date: '2026-12-28T17:08:09Z'
field_updated_at:
  status: '2026-12-28T16:56:54.625Z'
  assignee: '2026-12-28T16:56:54.625Z'
  content: '2026-12-28T17:08:09.958Z'
labels:
  - branches
dependencies: []
references:
  - internal/commands/cleanup_apply.go
  - docs/command-guide.md
modified_files:
  - internal/commands/cleanup_bulk_test.go
  - internal/commands/cleanup_apply.go
  - pkg/model/cleanup.go
  - internal/output/cleanup.go
  - internal/commands/capabilities.go
  - internal/output/cleanup_test.go
  - docs/command-guide.md
  - docs/roadmap.md
  - .groma/systems/gha/containers/gha-cli/components/branch-commands.md
  - internal/commands/capabilities_test.go
  - docs/releases/UNRELEASED.md
  - docs/releases/TEMPLATE.md
  - README.md
  - docs/design.md
  - skills/gha/SKILL.md
priority: medium
type: enhancement
ordinal: 74000
workflow_history:
  - at: '2026-12-28T16:56:29Z'
    status: To Do
  - at: '2026-12-28T16:56:54Z'
    from: To Do
    status: In Progress
  - at: '2026-12-28T17:01:36Z'
    checked: {ac: [1, 2, 3], dod: [1, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Allow bulk local cleanup to remove eligible branches without retiring linked worktrees. Branches checked out in linked worktrees stay protected. Preserve the existing default and safety checks.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bulk local cleanup supports an explicit branches-only option in preview and execution. Linked worktrees and their branches are retained.
- [x] #2 Conflicting worktree selections are rejected. Existing merged-PR, date, origin and force protections still apply.
- [x] #3 Document the option and verify it with real Git worktrees and structured output.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Roadmap is mapped and all documentation is current
- [ ] #2 CI passes, test coverage is 94.51%+
- [x] #3 No `--confirm` arguments - the default call executes, `--dry-run` is the alternative
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Add --all --local-branches-only as a self-contained local-ref mode. It implies --local and rejects --origin and --worktree. Keep linked checkout protection in the existing Git adapter, expose the mode and retained worktree in reports, and verify preview and execution with real Git.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified that --all --local-branches-only selects local refs, rejects --origin and --worktree, and preserves linked worktrees even when --force names a checked-out branch. Existing bulk worktree cleanup tests still pass. make check passed lint and race tests at 95.2%. The rebuilt CLI passed a read-only JSON smoke check and Groma architecture-check passed on a temporary committed snapshot. Hosted CI is pending publication.

Prepared upgrade guidance in docs/releases/UNRELEASED.md and linked it from the release template. Carry the guidance into the next versioned release notes containing TASK-033. Existing --local commands retain their behaviour; switch a bulk command to --local-branches-only when linked worktrees should stay.

Audited cleanup documentation for publication. README shows both bulk modes, the design guide records the target boundaries, and the bundled skill checks the installed flag before recommending it.
<!-- SECTION:NOTES:END -->
