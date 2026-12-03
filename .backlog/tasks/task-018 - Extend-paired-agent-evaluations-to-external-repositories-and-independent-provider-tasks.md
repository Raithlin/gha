---
id: TASK-018
title: >-
  Extend paired agent evaluations to external repositories and independent
  provider tasks
status: To Do
assignee: []
created_date: '2026-10-25T13:55:00Z'
updated_date: '2026-11-16T07:41:00Z'
labels:
  - roadmap
  - evidence
dependencies: []
references:
  - docs/roadmap.md
  - DESIGN.md
  - docs/agent-efficiency-evaluation.md
  - docs/agent-efficiency-test-results.md
priority: low
type: task
ordinal: 59000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred evidence study. The existing paired results are mixed and do not establish a general GHA efficiency advantage: simple branch checks used more tokens with GHA, while the broader GHA-shaped scenarios used fewer overall and PR inspection favored gh. No current roadmap decision requires a larger benchmark. Revisit this task only when a specific product decision or public efficiency claim depends on whether GHA improves agent correctness or token use beyond git/gh. Define that decision and the result that would change it first, then scope the smallest paired evaluation using independently written tasks on relevant external repositories. Keep correctness and limitations alongside token measurements.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Add independently defined tasks on additional external repositories, using the same task and repository snapshot with and without GHA and pinned agent model/instructions.
- [ ] #2 Retain complete raw run records and task definitions, recording full-run tokens, completion, elapsed time, and objective correctness.
- [ ] #3 Report tokens per correct result alongside correctness and limitations; blind human review assesses subjective quality.
- [ ] #4 Publish reproducible methods and results in the agent-efficiency documentation and explain implications for roadmap choices without treating measurements as CLI contracts.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Roadmap is mapped and current
- [ ] #2 CI passes, test coverage is 95%+
<!-- DOD:END -->
