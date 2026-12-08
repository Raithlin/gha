# Roadmap

GHA adds value when it combines signals, provides a stable automation contract,
makes scope or risk explicit, or guides a safe multi-step workflow. It
complements Git and `gh`; it should not duplicate a direct command that is
clearer. See the [Command Value Test](design.md#command-value-test).
Use `gha capabilities --format json` for the exact command inventory; this
roadmap groups shipped workflows and tracks product gaps.

Last checked against the local implementation on **27 October 2026**. Delivered
means implemented in this checkout; it does not establish availability in an
older installed binary or a published release. The source and test links below
record the basis for each status.

When GHA automates an explicitly requested outcome, it must inspect the
relevant state, show planned local and remote effects, respect dry-run and
preflight safety boundaries, and report what actually happened.

## Delivered

- **Repository creation (TASK-009):** preview the checkout, GitHub target, and
  branch mapping before creating an empty repository. Explicit confirmation
  adds HTTPS origin, publishes the selected commit, sets local upstream and
  GitHub default, and optionally renames the local branch. Per-step outcomes
  identify the next action after partial success. See the
  [command guide](command-guide.md#create-a-github-repository-from-a-checkout)
  and [workflow tests](../internal/commands/repo_create_test.go).
- **Pull requests:** bounded listings, decision-ready review, and a read-only
  preparation workflow with guarded creation and bounded, source-reported local
  description drafts. Reviewed pull-request content can be created by default
  while `--dry-run` previews without writing. Mutation mode simplification is
  complete: `--dry-run` selects preview mode, with explicit targets, preflight
  checks, and safety guardrails retained. See the [PR workflow tests](../internal/commands/pr_test.go),
  [listing tests](../internal/commands/prs_test.go), and [review service](../internal/review/service.go).
- **Releases:** published-release discovery, read-only notes, guarded release
  publication, and exact-ref tag publication. Release preflight checks committed
  reviewed notes when the selected workflow declares `GHA_RELEASE_NOTES_DIR`;
  this repository's workflow publishes those notes with GoReleaser. Tag and
  release publication report partial completion when a push fails after local
  tag creation. A successful push or observed workflow trigger does not prove a
  completed GitHub Release. See the [release service](../internal/release/service.go),
  [reviewed-notes tests](../internal/release/checkout_test.go),
  [tag tests](../internal/commands/tag_test.go), and [release workflow](../.github/workflows/release.yml).
- **Branches:** bounded inventory with explicit origin refresh, safety
  inspection, create/publish/rename/delete workflows, read-only cleanup
  candidates, provider safety checks bound to the origin write target, and
  read-only operation preflight before branch mutation plans or writes. Create,
  rename, and delete report completed and failed effects on execution failure,
  including checkout switches, with a nonzero exit and separate diagnostics.
  Origin rename updates its two remote refs atomically. Delivered in TASK-003;
  see the [branch workflow tests](../internal/commands/branch_mutation_test.go)
  and [partial-failure regressions](../internal/commands/branch_partial_test.go).
- **Git worktrees:** structured inventory and guarded add/remove with dry-run,
  default execution, dirty/locked/prunable safety, and cross-worktree branch
  deletion and cleanup checks. See the [worktree command tests](../internal/commands/worktrees_test.go)
  and [local worktree service tests](../internal/git/worktrees_test.go).
- **PR worktree lifecycle:** `pr checkout` combines fresh PR/review signals,
  isolated checkout and non-destructive resume with explicit fork push targets.
  `pr retire` explains keep/remove decisions and preserves dirty, ignored,
  unpublished, locked or ambiguous work while retaining branches. New work
  composes worktree creation with `pr create`. Delivered in TASK-004; see the
  [lifecycle guide and value assessment](pr-worktree-lifecycle.md),
  [command regressions](../internal/commands/pr_worktree_test.go) and
  [Git safety tests](../internal/git/pr_worktree_test.go).
- **Repository analysis:** offline worktree, history, storage, and large-file
  analysis. See the [analysis tests](../internal/commands/analyze_test.go).
- **Agent guidance:** install, list, and uninstall for Codex, Claude Code, Pi,
  OpenCode, GitHub Copilot, Gemini CLI, Cursor, Hermes Agent, and OpenClaw, with
  recorded destination ownership and modified-skill preservation. `agent list`
  reports recorded installations and current files, rather than discovering
  unconfigured harnesses. See the [installer tests](../internal/commands/agent_test.go)
  and [inventory tests](../internal/commands/agent_list_test.go).
- **Guidance updates:** `gha update` discovers the latest published release and
  refreshes skills and managed instructions at recorded destinations; the GHA
  executable is not updated. Updates already check the skill's declared required
  capabilities against the current binary and preserve incompatible skills.
  See the [update tests](../internal/commands/update_test.go) and
  [compatibility tests](../internal/commands/skill_compatibility_test.go).
- **Harness setup (TASK-007):** `gha agent install` lists detected and supported
  harnesses in a terminal. Select one or more by number, review the destinations,
  and confirm or cancel. Redirected sessions retain automatic detection.
  `--agent`, `--binary-only`, and `--dry-run` remain available for automation.
  See the [installation guide](command-guide.md#agent-guidance-installation).
- **Compact default guidance:** a held-out local pilot and PR/release check
  supported shortening the always-present GHA instructions while keeping the
  detailed skill installed for explicit use. Managed and user-modified skill
  preservation remains in place. See the [evaluation results](agent-efficiency-test-results.md)
  and [bundled guidance](../skills/gha/SKILL.md).
- **Automation contract:** `gha version` build identification, a versioned
  capability inventory, structured output, and a CI-enforced 95%
  statement-coverage gate. See the [capability inventory](../internal/commands/capabilities.go),
  [contract tests](../internal/commands/capabilities_test.go), and [CI workflow](../.github/workflows/ci.yml).
- **Coverage and project status (TASK-005):** CI job summaries report measured
  total statement coverage while retaining the 95% gate. README badges follow
  default-branch CI and releases including prereleases. The CI badge covers
  the job that enforces coverage; there is no separate coverage badge. See
  [reporting configuration](development.md#coverage-summaries-and-project-badges).

Release CI readiness now accepts completed skipped and neutral checks alongside
successful validation, reports individual blockers, and evaluates required
checks plus exact-commit workflow runs and attempts. The regression covers
native skips alongside successful Arch, Debian, and Fedora package validation.
Unavailable policy and incomplete provider inventories block publication.
See the [readiness policy](command-guide.md#release-ci-readiness),
[CI evaluator](../internal/release/ci.go), and
[provider regression tests](../internal/github/release_ci_test.go).

The 27 October release-exercise defects are implemented in this checkout:
Go-installed build identity falls back to embedded module/VCS metadata
(TASK-024), unpublished preparation branches return a structured blocked release
plan (TASK-025), and pruned upstreams expose an explicit unavailable reason
(TASK-026). See the [build identity tests](../internal/buildinfo/buildinfo_test.go),
[unpublished-branch regressions](../internal/commands/release_publish_test.go),
and [upstream-ref tests](../internal/git/branches_test.go).

Release builds ignore generated root `dist/` output so Go records a clean checkout accurately (TASK-031). Regression builds verify that tracked edits and untracked source still report a dirty checkout.

`gha release status <tag>` now follows publication without changing the tag
(TASK-011.01). It resolves the exact remote commit, matching workflow run and
attempt, and hosted release state. Optional bounded waiting preserves the
latest observation on timeout or cancellation. See the
[command guide](command-guide.md#follow-release-publication).

## Next

Priorities are ordered by expected user value and prerequisite:

The 27 October release exercise adds the following work before the remaining
audit priorities. The exercise published Plasma Shortcut Explorer v0.1.4 after
a failed v0.1.3 package build; GHA correctly distinguished tag publication from
an unverified release workflow.

- **Release asset verification (TASK-011.02):** `gha release assets` provides a
  bounded inventory with completeness, draft/prerelease state, and provider
  digests. `gha release verify` checks downloaded bytes against supported
  provider digests and optional `SHA256SUMS` or `checksums.txt`, including the manifest's provider
  digest. It reports missing, unsupported, incomplete, and mismatched evidence
  explicitly and refuses unsafe or existing destinations. See the
  [command guide](command-guide.md#inspect-and-verify-release-assets).

TASK-011 records the proceed decision: these workflows close an observed
release-completion gap beyond raw provider display. Release status and asset
verification are available in this checkout. The prerequisite diagnostics are
implemented above.
Original audit priority numbers below are retained for existing task references.

| Priority | Current implementation evidence | Remaining gap |
| --- | --- | --- |
| 4. Package managers | [Homebrew tap](https://github.com/Raithlin/homebrew-tap) installs published macOS binaries; [GoReleaser](../.goreleaser.yaml) defines native Linux packages and checksums; [skill compatibility](../internal/commands/skill_compatibility.go) is enforced. | TASK-006 delivers maintained distribution with native install/upgrade CI and verified tap credentials. Linux packages first ship in a release containing this configuration. See [distribution](package-distribution.md) for the Linux decision and release requirements. |
| 6. Coordinated cleanup — High priority | [Cleanup inspection](../internal/branch/cleanup.go) offers offline reachability or fresh exact merged-PR head evidence and linked-worktree retirement previews; [branch delete](../internal/commands/branch.go) owns individual writes. | TASK-008 implements selected worktree retirement and local/origin deletion with revalidation, per-target recovery and confirmed branch-specific force; bulk selection and already-deleted origin handling shipped in [PR #38](https://github.com/Raithlin/gha/pull/38). TASK-008.01 adds a shared date cutoff for review and apply. |
| 7. Repository creation | The [command tree](../internal/commands/root.go) and [inventory](../internal/commands/capabilities.go) have no `repo create` command. | Coordinate repository creation, remote setup, and optional branch publication with per-step recovery. |

4. **Package-manager distribution (TASK-006, implemented).** The Homebrew tap starts with
   v0.3.0-alpha; release configuration generates the cask plus Debian, Fedora,
   and Arch packages. Native packages will first ship in a release containing
   that configuration. Package managers own executable upgrades; guidance
   refresh retains capability checks and modified-skill preservation. Hosted
   Linux repositories and AUR submission are deferred. Native installation,
   upgrade, guidance-preservation, and tap credential checks are covered by CI.
   Package installation checks gate release publication and run on PRs labelled
   `ci:packages` or manual request, with superseded runs cancelled (TASK-032).
6. **Safely clean up merged PR branches and leftover worktrees (TASK-008,
   High priority).** The current reachability-based listing can miss branches
   whose PRs were squash-merged or rebased. Combine verified merged-PR evidence
   with local commit and worktree state so those branches can be cleaned up
   without requiring a force override. Identify linked worktrees that block
   deletion, such as `/tmp/gha-task-006-worktree`, and allow explicitly selected,
   eligible leftovers to be retired before their branches are deleted. Preserve
   post-merge commits, unpublished work, dirty or locked worktrees, and primary
   or current checkouts. Keep inspection read-only and bounded, expose evidence
   and uncertainty in JSON and readable output, and provide a complete dry-run
   preview with per-target results and partial-failure recovery. Inspection uses
   `branches cleanup --merged-prs`; `branches cleanup apply --all --local` cleans
   eligible local branches and linked worktrees in one operation. Explicit
   branch names remain available, and `--origin` optionally selects GitHub refs.
   Historical merged PRs remain usable after GitHub deletes origin branches.
   `branches cleanup apply <branch...>` also executes
   explicit local/origin targets and selected linked-worktree retirement. A named
   `--force <branch>` may discard commits and checkout files only after explicit
   branch-name confirmation; the override never extends to other branches.
   TASK-008.01 adds `--before YYYY-MM-DD` for review and apply. The filter uses
   the local tip's committer timestamp and an exclusive local calendar date.
   TASK-008.02 removes the cleanup branch cap and supports `--all` in review
   and apply. CLI help documents both `--all` and the date cutoff. Read-only
   review defaults to 30 branches when neither `--all` nor `--limit` is supplied.

## Deferred

Each proposal must pass the Command Value Test before entering the delivery
sequence.

- **Raw release display:** keep `gh release view` for simple provider inspection.
  The status/wait and asset-verification workflows above now have concrete
  evidence for delivery; this does not justify a thin `gha release show` alias.
- **Later phases:** product analytics, a TUI dashboard, plugins, offline
  synchronization, and additional providers such as GitLab and Azure DevOps.

## PR completion (TASK-012)

**Proceed with a bounded completion workflow proposal.** Keep using
`gh pr merge` for standalone merges. The proposal passes the
[Command Value Test](design.md#command-value-test) by combining live provider
readiness and local retirement safety, previewing their effects, and giving
agents a structured way to recover when only one operation succeeds.
The first slice is implemented under TASK-012.01. See the
[completion command contract](command-guide.md#complete-a-reviewed-pr).

### Scenario comparison

| Scenario | Observed evidence | Direct baseline and expected GHA benefit |
| --- | --- | --- |
| Successful squash merge | [PR #46](https://github.com/Raithlin/gha/pull/46) was merged to `master` at `e173602`. GitHub records the required Build and Test check passing and a head-ref deletion two seconds after the merge. The repository has automatic head-branch deletion enabled. The timeline does not establish which client performed the merge or deletion. | `gh pr merge 46 --repo Raithlin/gha --squash --match-head-commit <reviewed-sha>` is sufficient for the merge itself. When the provider handles the branch and there is no linked checkout to retire, coordination saves no cleanup step. |
| Reviewed head changes | [PR #46's commit history](https://github.com/Raithlin/gha/pull/46/commits) includes `cf3abba` before the final head `ad7fd29`. These are real revisions for a stale-head comparison. No stale merge was attempted. | [GitHub CLI](https://cli.github.com/manual/gh_pr_merge) already accepts the reviewed SHA as a merge constraint. GHA would bind the same SHA to readiness and the preview, surface the mismatch before submission, and require a fresh review decision. The provider-side constraint still guards the race after preflight. |
| Readiness is incomplete or ambiguous | A read-only GHA review of #46 returned successful CI, resolved threads, and unknown mergeability. GitHub reported `REVIEW_REQUIRED` on that already merged PR. This is a post-merge observation, not evidence of a pre-merge outage or a policy bypass. | For an open PR an operator must inspect provider state, required checks, reviews and any extra completion criteria, then decide whether the evidence suffices. GHA would report unavailable required inputs and block before submission. An authoritative merged state takes precedence when resuming cleanup. |
| Cleanup after the merge | A GHA retirement dry run for #46 against this main checkout returned `keep`. [GitHub CLI issue #14537](https://github.com/cli/cli/issues/14537) reports removal of an unrelated worktree and branch by name. [The installed gh version's source](https://github.com/cli/cli/blob/v2.103.3/pkg/cmd/pr/merge/merge.go) still permits local cleanup for a URL selector without `--repo` and contains the linked-worktree removal path. The destructive case was not reproduced. | For an explicitly selected linked checkout, the safe baseline is to omit `--delete-branch`, verify the merge, then run GHA retirement preview and apply. Coordination would remove the manual handoff and aggregate the result while preserving the retirement guardrails and the local branch. |

The proposed savings are fewer manual lookups, less transfer of target and SHA
between commands, and explicit recovery when merge and retirement have
different outcomes. The existing review and retirement commands already cover
parts of the baseline. No paired timing or token measurement was performed.

### Proposed first slice

- Require the base repository, expected base branch and PR number, full expected head SHA from the
  reviewed revision, and an explicit merge method. Execute by default after
  preflight when called without `--dry-run`.
  An optional retirement requires an explicit source checkout and exact linked
  worktree path. Resolve the head repository and ref independently and verify
  the checkout association. No checkout selection by branch name alone.
- Use fresh provider evidence for lifecycle state, draft state, base and head
  identity, permitted method and applicable merge policy, mergeability, required
  checks for the expected head, required reviews, applicable thread resolution,
  and merge permission. Reuse GHA review where its evidence suffices. Report
  each input with freshness and a reason when unavailable. Cached, ambiguous
  or inaccessible required evidence blocks apply. An optional signal may be
  unavailable only when it is established to be outside the applicable policy.
  GitHub still enforces its current rules when the merge is submitted.
- Dry run performs read-only provider and local inspection. Report the exact
  merge target, SHA and method, decision and blockers, any provider-configured
  head deletion, and the requested worktree's eligibility after a confirmed
  merge. Preview may predict a keep or conditional retirement. It performs
  no fetch, merge, enqueue, checkout change, or removal. Recompute preflight
  on apply and submit the expected SHA as a provider-side merge condition.
- Limit the first slice to immediate merges. Queue-required PRs, auto-merge,
  admin bypass, and explicit branch deletion stay outside this workflow.
  After confirmed merge, rerun retirement checks before removing the requested
  worktree. Preserve the branch and any checkout with dirty or ignored files,
  unpublished commits, uncertain history or association, or other existing
  retirement blockers.
- Return equivalent structured JSON and terminal results with separate merge
  and retirement outcomes and an actionable next step. If submission times
  out, reconcile provider lifecycle before retrying or touching local state.
  If GitHub confirms the matching PR revision merged, resume only retirement
  and revalidate the exact path and association. If the revision differs or
  cannot be confirmed, stop for inspection. If cleanup fails, retain the merge
  result, report the failed step, and allow cleanup-only retry. Treat an
  already absent worktree as complete only when it matches the requested
  retirement context. Never repeat a confirmed merge.

## Evidence for agent efficiency

Before adding product analytics, maintain a reproducible paired evaluation of
agent workflows. Run the same task and repository snapshot with and without GHA,
pin the agent model and instructions, and record complete run token usage,
completion, elapsed time, and objective task correctness. Report tokens per
correct result alongside correctness; a shorter failed run is not an
improvement. Keep the raw run records and task definitions for audit. See the
[test results](agent-efficiency-test-results.md) and
[evaluation method](agent-efficiency-evaluation.md).

The [implemented-capability sweep](agent-efficiency-test-results.md#all-implemented-capabilities)
now covers PR review, branch safety, and release preparation in addition to
the offline pilot. Blind human review is still required for subjective quality
criteria. Results inform roadmap choices; they are not GHA command contracts.

Measure developer terminal effort separately: commands and characters entered,
time to a correct decision, and mistakes or rework. Compare familiar-use and
first-use paths. Agent token usage does not measure developer keystrokes.

The three-arm pilot and the 48-attempt implemented-capability sweep compared
binary-only, compact guidance, and the bundled skill with its install guidance.
The short guide matched the full skill's reviewed correctness with fewer
tokens in both runs. A follow-up [git/gh-only control](agent-efficiency-test-results.md#gitgh-only-control)
matched the short guide's 14/14 correctness on seven comparable scenarios;
the short guide used 30% fewer tokens overall, but the prompts were designed
around GHA's commands and PR inspection favored `gh`. A small independently
written local test then supported compact default guidance with the detailed
skill still installed. Next, test additional external repositories and
independent provider tasks, then measure human terminal effort.
