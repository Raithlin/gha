---
type: C4 Component
title: Agent guidance installation and ownership
status: stable
groma:
  id: agent-integration
  parent: gha-cli
  code:
    - scanner: go
      file: internal/commands/agent.go
    - scanner: go
      file: internal/commands/agent_list.go
    - scanner: go
      file: skills/gha/embed.go
    - scanner: go
      file: internal/commands/agent_install_tui.go
  group: Agent guidance
  technology: Go embed; local Markdown and JSON files; SHA-256
description: Manages bundled skills and instruction blocks for supported coding agents.
---

Embeds the shipped SKILL.md and AGENT-GUIDANCE.md, installs and uninstalls managed blocks and skill files, and lists recorded installations. The interactive installer reports detection per harness, validates existing guidance for all selected destinations, and waits for confirmation after showing the preview. Detection and explicit options support unattended installs. A versioned ownership JSON file under os.UserConfigDir()/gha tracks destinations and skill digests. Ownership checks preserve shared destinations and user-modified or unowned skills; writes use temporary-file replacement.

## Relationships

| Source | Target | Description | Technology |
| --- | --- | --- | --- |
| [agent-integration](agent-integration.md) | [coding-agent-harnesses](../../../../../externals/coding-agent-harnesses.md) | Installs managed guidance | Local Markdown files |
| [internal/commands/agent_list.go](../../../../../../internal/commands/agent_list.go) | [internal/output/review.go](../../../../../../internal/output/review.go) | Renders workflow result | Go output functions |
