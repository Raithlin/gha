---
id: TASK-018
title: Evaluate agent and developer workflow efficiency
status: To Do
assignee: []
created_date: '2026-10-25T13:55:00Z'
updated_date: '2026-12-28T15:01:40Z'
field_updated_at:
  labels: '2026-12-28T15:01:40.145Z'
  content: '2026-12-28T15:01:40.145Z'
labels:
  - roadmap
  - evidence
  - deferred
dependencies: []
references:
  - docs/roadmap.md
  - docs/design.md
  - docs/agent-efficiency-evaluation.md
  - docs/agent-efficiency-test-results.md
priority: low
type: task
ordinal: 59000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Revisit when an identified product decision or public claim depends on GHA workflow value. Define what result would change the decision and run the smallest relevant comparison with git and gh. Share scenarios, baselines and correctness criteria where they fit. Keep agent and human measurements distinct.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 For agent comparisons, use independently defined tasks on relevant external repositories, matching repository snapshots and pinned models and instructions. Record full-run tokens, completion, elapsed time and objective correctness, and report tokens per correct result.
- [ ] #2 For developer comparisons, cover familiar-use and first-use terminal scenarios. Record commands and characters entered, elapsed time to a correct decision, mistakes and rework.
- [ ] #3 Retain task definitions and raw observations, use blind human review for subjective quality, and publish reproducible methods, results, limitations and implications for the triggering decision.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Roadmap is mapped and current
- [ ] #2 CI passes, test coverage is 95%+
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Consolidates the developer terminal-effort study from TASK-019. Existing paired results are mixed and do not establish a general efficiency advantage. Existing methods and results remain the baseline.
<!-- SECTION:NOTES:END -->
