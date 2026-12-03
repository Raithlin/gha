---
type: C4 System
title: GitHub CLI
status: stable
groma:
  id: github-cli-authentication
  technology: gh auth token and gh api subprocesses
---

The installed GitHub CLI provides an authenticated token fallback when GHA_GITHUB_TOKEN is empty. Checkout repository creation uses gh api for authenticated repository preflight, creation, and default branch selection. Other provider workflows use the GHA HTTP adapters.
