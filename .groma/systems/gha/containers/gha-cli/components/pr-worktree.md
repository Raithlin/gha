---
type: C4 Component
title: PR checkout and completion results
status: stable
groma:
  id: pr-worktree
  parent: gha-cli
  code:
    - scanner: go
      file: pkg/model/pr_worktree.go
    - scanner: go
      file: pkg/model/pr_completion.go
description: Carries explicit PR targets, worktree decisions, provider evidence and separate merge and retirement outcomes.
---
