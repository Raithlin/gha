---
type: C4 Component
title: Checkout repository creation
status: stable
groma:
  id: repo-create
  parent: gha-cli
  code:
    - scanner: go
      file: internal/commands/repo_create.go
description: Preflights and creates a GitHub repository from an explicit committed local branch.
---

Coordinates authenticated GitHub repository checks and creation with local remote setup, opt-in rename, exact commit publication, upstream configuration and default branch selection. Preview leaves both destinations untouched. Confirmed execution records each completed effect and gives recovery guidance at the first failed step.

## Relationships

| Source | Target | Description | Technology |
| --- | --- | --- | --- |
| [repo-create](repo-create.md) | [git-and-repository-storage](../../../../../externals/git-and-repository-storage.md) | Publishes selected checkout commit | Git subprocesses |
| [repo-create](repo-create.md) | [github-cli-authentication](../../../../../externals/github-cli-authentication.md) | Creates and configures repository | Authenticated gh api subprocess |
