---
id: TASK-009
title: Create repositories from existing checkouts
status: Done
assignee:
  - Codex
created_date: '2026-10-25T13:54:00Z'
updated_date: '2026-12-28T15:01:24Z'
field_updated_at:
  status: '2026-12-28T15:01:24.604Z'
  labels: '2026-12-28T15:01:24.604Z'
  content: '2026-12-28T15:01:24.605Z'
labels:
  - roadmap
dependencies: []
references:
  - docs/roadmap.md
  - docs/design.md
  - repo-create
  - https://github.com/Raithlin/gha/pull/46
modified_files:
  - internal/commands/repo_create_test.go
  - internal/commands/repo_create.go
  - internal/commands/root.go
  - internal/commands/capabilities.go
  - docs/command-guide.md
  - docs/roadmap.md
  - .groma/systems/gha/containers/gha-cli/components/repo-create.md
  - .groma/systems/gha/containers/gha-cli/components/cli-runtime.md
  - .groma/externals/github-cli-authentication.md
  - internal/commands/capabilities_test.go
priority: medium
type: feature
ordinal: 42000
workflow_history:
  - at: '2026-12-28T15:01:24Z'
    from: In Progress
    status: Done
    checked: {dod: [2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Roadmap Next item 7. Creating a provider repository from an existing checkout can require coordinated remote setup and branch publication; partial success must be recoverable. Add gha repo create only when this exceeds the value of gh repo create.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Document a Command Value Test decision establishing workflow value beyond gh repo create before adding the command.
- [x] #2 An accepted command previews owner, name, visibility, default branch, origin target, and intended local/remote effects with --dry-run and checks repository and remote conflicts before writing.
- [x] #3 Choosing the GitHub default branch is separate from explicit local trunk renaming; the local branch is never renamed implicitly.
- [x] #4 The workflow supports publishing the selected committed branch and setting its upstream, with explicit mutation targets and safety guardrails.
- [x] #5 Structured per-step outcomes and recovery guidance cover partial repository creation, remote setup, branch rename, and publication; tests, text output, capability inventory, and documentation cover those contracts.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Roadmap is mapped and current
- [x] #2 CI passes, test coverage is 95%+
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Add an explicit, confirmed create-from-checkout workflow with read-only preflight for repository, origin and committed source branch. Keep local rename opt-in, publish the selected branch with explicit refs and upstream, and verify the GitHub default. Report per-step effects and recovery in JSON and text. Test preflight, success and partial failure before refreshing docs, capabilities and architecture and publishing the verified branch.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Command Value Test — pass (2026-12-03). `gh repo create OWNER/NAME --private --source . --remote origin --push` already covers basic creation, source checkout, remote naming and an initial push. Its documented interface uses the configured default branch and provides no dry-run, explicit source-to-destination branch mapping, or structured step and recovery contract (https://cli.github.com/manual/gh_repo_create). GHA adds value by checking the provider name and checkout together before any write, previewing exact local and GitHub effects, and identifying the next safe action when a write has already succeeded. Keep plain creation with gh.

Implemented and verified locally at 4463902. `make check` passed with 95.1% total statement coverage. `make architecture-check` passed with Groma 0.7.7 and `make test-architecture` passed 14 tests. Verified a live authenticated, write-free GitHub preview and the capability inventory. Tested exact commit publication and mapped upstream with real Git against a local bare repository, and simulated provider writes and partial failures. Hosted CI is pending the separately requested PR, so its combined Definition of Done item is still open. No disposable GitHub repository was created.

PR #46 review fixes at cf3abba. Preflight uses exact local branch ref lookup before contacting GitHub, and upstream setup uses the full remote-tracking ref. Both real-Git regression cases failed before the fix and passed afterward. `make check` passed at 95.1% and the committed architecture check passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Delivered checkout-to-GitHub repository creation with exact branch publication and structured recovery. PR #46 merged after Build and Test passed on its final head ad7fd2908746688ed0a94afc766bee589fc85d2a with the 95% coverage gate. Included in v0.4.0-beta.2.
<!-- SECTION:FINAL_SUMMARY:END -->
