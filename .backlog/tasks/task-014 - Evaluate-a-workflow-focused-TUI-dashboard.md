---
id: TASK-014
title: Evaluate a workflow-focused TUI dashboard
status: To Do
assignee: []
created_date: '2026-10-25T13:55:00Z'
updated_date: '2026-10-29T14:47:00Z'
labels:
  - roadmap
  - deferred
dependencies: []
references:
  - docs/roadmap.md
  - DESIGN.md
priority: low
type: spike
ordinal: 64000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred later-phase proposal: a TUI dashboard. The current capability inventory explicitly marks dashboard unavailable; the agent-install TUI is a separate Next item.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Identify concrete developer decisions or workflows a dashboard improves beyond current terminal commands.
- [ ] #2 Assess navigation, data freshness/uncertainty, bounded queries, and maintenance cost without weakening JSON-first command contracts.
- [ ] #3 Record a Command Value Test decision and scope follow-on work only if evidence supports proceeding.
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
