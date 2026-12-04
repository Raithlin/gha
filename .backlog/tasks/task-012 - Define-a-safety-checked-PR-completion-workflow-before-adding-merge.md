---
id: TASK-012
title: Define a safety-checked PR completion workflow before adding merge
status: Done
assignee:
  - Codex
created_date: '2026-10-25T13:55:00Z'
updated_date: '2026-12-03T20:29:00Z'
labels:
  - roadmap
  - evidence
dependencies: []
references:
  - docs/roadmap.md
  - docs/design.md
modified_files:
  - docs/roadmap.md
priority: low
type: spike
ordinal: 62000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evaluate whether coordinating PR readiness, merge and checkout retirement adds enough value beyond gh pr merge. The spike records the decision and any bounded proposal in docs/roadmap.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Assess real completion scenarios against direct gh pr merge and record whether coordination passes the Command Value Test.
- [x] #2 Any proposed workflow identifies required readiness signals, uncertainty, explicit targets, preflight, dry-run effects, and recovery behavior.
- [x] #3 Record a defer/reject/proceed decision and leave merging with gh unless a broader justified workflow is specified.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Roadmap is mapped and current
- [x] #2 CI passes, test coverage is 95%+
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Verify the master baseline and read-only provider evidence. Compare explicit gh merge and existing GHA review/retirement against a coordinated workflow. Record the Command Value Test decision and bounded proposal in the roadmap and close this spike.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation: GitHub Build and Test passed on the verified e173602 baseline. Local make check passed, including lint, race tests and 95.1% statement coverage. This branch changes only the task record and roadmap. Git diff --check passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Proceed with the bounded PR completion proposal in docs/roadmap.md. Standalone merges remain with gh pr merge. Confirmed live master at e173602 and the separate TASK-009 closeout at 8e2c233. Observed PR #46 merged with its required check passing and a subsequent head-ref deletion, GHA review reporting unknown mergeability on the merged PR, and GHA retirement preview retaining this main checkout. The stale-head case and reported gh worktree issue were evaluated from actual revisions, provider documentation and versioned CLI source, without executing either case. The proposal earns its place by coordinating pinned readiness, explicit opt-in retirement and recovery. Savings are expected; no benchmark, implementation, or live merge was performed.
<!-- SECTION:FINAL_SUMMARY:END -->
