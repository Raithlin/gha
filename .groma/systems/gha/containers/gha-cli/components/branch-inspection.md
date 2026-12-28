---
type: C4 Component
title: Branch inspection and cleanup candidates
status: stable
groma:
  id: branch-inspection
  parent: gha-cli
  code:
    - scanner: go
      file: internal/git/branches.go
    - scanner: go
      file: internal/git/cleanup.go
    - scanner: go
      file: internal/git/cleanup_report.go
  group: Branches and checkouts
  technology: Git subprocesses
description: Reads bounded local branch and cached-origin state.
---

BranchLister reads refs, upstream divergence, current checkout and sanitized origin metadata using Git. Missing configured upstreams report upstream_gone with unavailable counts. Origin remote-tracking data is cached until an explicit refresh fetches and prunes origin. Local cleanup classifies branches by reachability and can exclude tips by an exclusive local calendar date. Read-only reporting compares local commits to the base or exact PR head without fetching missing objects, and reads bounded tracked, untracked and ignored worktree status entries. Given verified merged-PR evidence, the adapter previews linked-worktree retirement through the existing PRWorktree safety checks.

## Relationships

| Source | Target | Description | Technology |
| --- | --- | --- | --- |
| [branch-inspection](branch-inspection.md) | [git-and-repository-storage](../../../../../externals/git-and-repository-storage.md) | Inspects branch refs | Git subprocesses; explicit fetch |
| [internal/git/cleanup.go](../../../../../../internal/git/cleanup.go) | [internal/git/pr_worktree.go](../../../../../../internal/git/pr_worktree.go) | Previews worktree retirement | PRWorktree dry-run |
