---
type: C4 Component
title: GitHub adapter
status: stable
groma:
  id: github-provider
  parent: gha-cli
  code:
    - scanner: go
      file: internal/github/client.go
    - scanner: go
      file: internal/github/release.go
    - scanner: go
      file: internal/github/release_ci.go
    - scanner: go
      file: internal/github/release_status.go
    - scanner: go
      file: internal/github/release_assets.go
    - scanner: go
      file: internal/github/pr_completion.go
  technology: Go net/http; HTTPS REST and GraphQL
  group: Provider integration
description: Maps GitHub APIs to workflow facts and writes.
---

GitHubClient implements CodeHostProvider and optional branch, release and PR completion operations. It retrieves PR identity with REST and uses GraphQL for review threads and merge policy decisions. Completion reads effective branch rules and sends the reviewed SHA to the immediate merge endpoint. Release operations read CI, tags, permissions and exact workflow attempts, and stream authenticated asset bytes. HTTP requests carry context and a 30-second client timeout. Git authentication is separate.

## Relationships

| Source | Target | Description | Technology |
| --- | --- | --- | --- |
| [github-provider](github-provider.md) | [github](../../../../../externals/github.md) | Queries workflow facts | HTTPS REST and GraphQL |
| [internal/github/client.go](../../../../../../internal/github/client.go) | [internal/interfaces/code_host_provider.go](../../../../../../internal/interfaces/code_host_provider.go) | Implements code-host operations | Go interface implementation |
