---
type: C4 Component
title: PR checkout and completion output
status: stable
groma:
  id: output-pr-worktree
  parent: gha-cli
  code:
    - scanner: go
      file: internal/output/pr_worktree.go
      symbol: PRWorktree
    - scanner: go
      file: internal/output/pr_completion.go
      symbol: PRCompletion
description: Renders the same worktree and completion outcomes in text, JSON and YAML.
---
