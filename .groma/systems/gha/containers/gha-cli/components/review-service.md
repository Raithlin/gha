---
type: C4 Component
title: Pull-request and release discovery service
status: stable
groma:
  id: review-service
  parent: gha-cli
  code:
    - scanner: go
      file: internal/review/service.go
    - scanner: go
      file: internal/review/pr_completion.go
  group: Pull requests and reviews
  technology: Go; context; goroutines
description: Combines code-host facts into review decisions, PR preflights, and release discovery.
---

Coordinates CodeHostProvider for filtered PR selection and authenticated identity, parallel PR, review and thread inspection, head check runs, and readiness summaries. It also owns PR creation preflight, bounded published release discovery and notes. The completion command reuses PR lookup and calls the provider completion interface for merge policy evidence and SHA-conditioned submission.

## Relationships

| Source | Target | Description | Technology |
| --- | --- | --- | --- |
| [internal/review/service.go](../../../../../../internal/review/service.go) | [internal/github/client.go](../../../../../../internal/github/client.go) | Retrieves PR signals | CodeHostProvider interface dispatch |
| [internal/review/service.go](../../../../../../internal/review/service.go) | [internal/interfaces/code_host_provider.go](../../../../../../internal/interfaces/code_host_provider.go) | Uses code-host contract | Go interface |
| [internal/review/pr_completion.go](../../../../../../internal/review/pr_completion.go) | [internal/github/pr_completion.go](../../../../../../internal/github/pr_completion.go) | Reads policy and conditions merge | Provider interface dispatch |
