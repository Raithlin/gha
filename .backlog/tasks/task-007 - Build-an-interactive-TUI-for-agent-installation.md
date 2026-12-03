---
id: TASK-007
title: Build an interactive TUI for agent installation
status: Done
assignee:
  - Codex
created_date: '2026-10-25T13:54:00Z'
updated_date: '2026-12-03T18:53:00Z'
labels:
  - roadmap
  - next
dependencies: []
references:
  - docs/roadmap.md
  - DESIGN.md
  - internal/commands/agent.go
  - docs/command-guide.md
  - agent-integration
modified_files:
  - internal/commands/agent_install_tui_test.go
  - internal/commands/agent_install_tui.go
  - internal/commands/agent.go
  - go.mod
  - go.sum
  - internal/commands/capabilities.go
  - docs/command-guide.md
  - docs/getting-started.md
  - README.md
  - docs/roadmap.md
  - skills/gha/SKILL.md
  - internal/commands/capabilities_test.go
  - .groma/systems/gha/containers/gha-cli/components/agent-integration.md
priority: medium
type: feature
ordinal: 41000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Roadmap Next item 5. Interactive users currently need to know and type agent names; setup should make supported harnesses and installation destinations discoverable.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Interactive installation lists detected and supported coding agents and supports selecting one or more without typing agent names.
- [x] #2 Before applying changes, the interaction previews the selected destinations and supports cancellation without writes.
- [x] #3 Explicit --agent selection remains suitable for scripts, --binary-only remains available, and noninteractive input does not hang awaiting a TUI.
- [x] #4 Tests and documentation cover selection, destination preview, cancellation, scripted use, and preservation of modified managed files.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Roadmap is mapped and current
- [x] #2 CI passes, test coverage is 95%+
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add regression tests for interactive numbered multi-selection, dry-run, destination preview, and cancellation.
2. Show detected and supported harnesses in a numbered terminal menu when stdin and stdout are TTYs. Preserve explicit flags and noninteractive detection. Reuse the existing install preflight, preview, and write paths.
3. Update CLI documentation and validate with the full coverage gate and a real pseudo-terminal.

Address PR #44 review: validate guidance for every selected target before preview or writes, and keep interactive detection errors local to the affected choice while preserving unattended error behavior. Add regressions for both reported cases.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented a numbered multi-selection menu for interactive stdin/stdout. Existing install preflight and preview run before approval; the apply step revalidates before writing. Explicit flags and redirected sessions retain their automated behavior.

Verified install and cancellation on a real pseudo-terminal with isolated configuration, including absence of skill, guidance, and ownership writes before confirmation. Piped dry-run, binary-only, and detected setup passed. Lint, full race suite, the local 95.0% coverage gate, coverage reporting tests, and architecture workflow tests passed. Hosted CI is pending publication.

Addressed both PR #44 P2 findings. All selected guidance is checked before preview and before writes. Interactive detection marks a failed harness unavailable without blocking other choices. Red/green regressions, real terminal checks for both reports, and make check at 95.0% passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
PR #44 merged at 1df799d. Interactive agent install supports numbered multi-selection, detection status per harness, destination preview and cancellation, and validates all selected guidance before writes. Unattended and explicit modes are preserved. Both review findings were resolved. Real terminal checks, make check (95.0%), architecture freshness, hosted Build and Test, CodeQL, and Linux and macOS package checks passed.
<!-- SECTION:FINAL_SUMMARY:END -->
