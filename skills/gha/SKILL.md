---
name: gha
description: Use GHA to inspect GitHub and local-repository workflows when its installed command can provide a safer, structured answer.
metadata:
  gha-required-capabilities: >-
    capabilities,version,analyze,branches,branches cleanup,branch show <name>,
    branch create <name>,branch publish <name>,branch rename <old> <new>,
    branch delete <name>,worktrees,worktree add <path>,worktree remove <path>,
    tag publish <name>,prs,review <number>,releases,
    release create-notes --since <timestamp>,release publish <version>,
    release status <tag>,release assets <tag>,release verify <tag>,update,
    agent list,agent install,agent uninstall,pr prepare,pr create,
    pr checkout <number>,pr retire <number>,branches cleanup apply <branch...>
---

# GHA

Use this skill in any repository when a GHA command can answer a GitHub or
local-repository question with a bounded, structured result. Prefer GHA's
domain output over ad-hoc Git parsing or raw provider output when its available
workflow covers the question. It complements rather than replaces `git` and
`gh`; use those tools directly when GHA does not add context, safety, or a
stable contract.

## Find the available GHA command

Use the installed `gha` command from the target repository. Confirm its actual
surface before relying on it:

```text
gha capabilities --format json
```

If you are developing GHA itself, rebuild after Go-source changes using the
project's documented build command, then invoke the resulting local binary
with the syntax appropriate to the current platform and shell.

Treat `capabilities` as the executable's source of truth. Do not assume a
command or feature is available because it appears in a roadmap or another
installation. Use JSON for agent decisions and assertions; use text output
when checking the human terminal experience.

The skill frontmatter lists the GHA commands it requires. Keep that capability
manifest aligned with the commands used in these instructions.

`gha version --format json` identifies the installed build. `gha dashboard` is
intentionally unavailable in current builds; do not attempt to launch it.
`help` and `completion` are standard Cobra assistance rather than GHA workflow
contracts.

## Inspect before implementing

Choose the narrowest read-only workflow that answers the question. Useful
local checks include:

```text
gha analyze --format json
gha branches --format json
gha branch show main --format json
gha worktrees --format json
```

Use `--path` to inspect another checkout rather than changing directories or
cloning it. Local branch and origin data can be cached or unavailable; retain
the state GHA reports instead of treating missing information as a negative
result.

When fresh origin-tracking refs are material to the decision, first obtain the
explicit refresh plan:

```text
gha branches --refresh-origin --dry-run --format json
```

This reports `origin_refresh.state: planned` and does not contact origin. Run the refresh without `--dry-run` after reviewing the plan:

```text
gha branches --refresh-origin --format json
```

It runs `git fetch --prune origin`, changing only cached remote-tracking refs;
the result reports `origin_state: refreshed` and
`origin_refresh.state: completed`. Do not use either flag for ordinary branch
inventory: `gha branches` never fetches implicitly.

## Publish an existing local branch

Use `gha branch publish <name>` when an agent needs a reviewable publication
plan for an existing, committed local branch that does not yet have an
upstream. It adds value beyond a direct push by reporting the explicit
`origin/<name>` target, cached-origin state, local upstream and divergence,
and provider push permission in the `BranchPublication` result.

First inspect the exact plan in structured output:

```text
gha branch publish feature/example --dry-run --format json
```

The command never fetches. Treat `origin_state` as freshness information.
An unavailable `permissions` or `can_push` signal is unknown, not a denial;
when publishing is attempted, Git's authenticated push result determines
whether the operation succeeds. An explicitly denied permission still blocks.
It refuses an already-tracked branch; use direct `git push` for that
straightforward update.

Run the publication without `--dry-run` after reviewing the plan:

```text
gha branch publish feature/example
```

## Other guarded workflows

Use the command that owns the requested workflow; inspect a dry run before any
command that supports one, and make a write only when it is explicitly
authorized.

```text
gha agent list --format json
gha agent install --agent codex --dry-run
gha agent install --agent codex
gha agent install --agent pi,opencode,copilot,gemini --dry-run
gha agent install --agent pi,opencode,copilot,gemini
gha agent uninstall --agent codex --dry-run
gha agent uninstall --agent codex
gha update --dry-run
gha update
gha update --dry-run --format json

gha pr prepare --head feature/reviews --format json
gha pr create --title "Improve reviews" --head feature/reviews --dry-run --format json
gha pr create --title "Improve reviews" --head feature/reviews

gha branch create feature/example --dry-run --format json
gha branch create feature/example --publish
gha branch rename old-name new-name --dry-run --format json
gha branch rename old-name new-name --origin
gha branch delete feature/example --local --dry-run --format json
gha branch delete feature/example --local
gha tag publish build-2026.09 --commit HEAD --dry-run --format json
gha tag publish build-2026.09 --commit HEAD
```

`agent install` offers numbered harness selection and a destination preview
in a terminal. With redirected input or output it installs for detected
harnesses without prompting. Detection uses setup directories and requires
no harness executables. Use `--agent` for explicit selection or `--binary-only` to skip setup. If no
harness is detected, it explains how to select one later. `agent list` reports harnesses recorded by GHA and whether their managed
instruction and skill files are present, missing, or unavailable. An empty
result does not mean that no other agent software is installed. `agent install`
and `agent uninstall` accept comma-separated harnesses; Pi, OpenCode, Copilot,
and Gemini share `~/.agents/skills/gha/SKILL.md`. Copilot has no separate
global instructions file in this workflow. These commands modify the selected
coding-agent configuration unless `--dry-run` is specified; inspect their
destinations with `--dry-run`. `gha update --dry-run` discovers the latest
published release and previews changes for recorded installations;
`gha update` applies the published skill and managed guidance while preserving
instructions outside the GHA-managed block; `--dry-run` previews without
writing. Before writing, it checks that this binary provides every GHA command
declared in the skill's compatibility metadata. An incompatible skill is
preserved; `gha update` does not update the executable. Release discovery
includes prereleases and reports unavailable sources in its structured result.
`pr prepare` is read-only and drafts a title and
body from up to 50 local commit subjects; changed file paths remain in JSON as
source context, not in the proposed body. JSON reports whether local refs were
available. Explicit `--title` and
`--body` values override the draft, and no fetch occurs. `pr create` repeats its
preflight and creates the provider pull request unless `--dry-run` is specified.
`branch create` changes only the
local checkout unless `--publish` is requested; branch publication, origin
rename, and origin deletion execute unless `--dry-run` is specified. `branch delete` always
requires an explicit `--local`, `--origin`, or both target. Its `--force` flag
overrides documented safety guardrails and should be used only after
independent verification.

`tag publish` reports local and origin tag collisions and resolves its commit
before writing; inspect the dry run first. It creates the local tag, then
pushes only that tag ref. If the push fails, inspect the reported partial state
before retrying.

`gha branches cleanup --format json` is a read-only, bounded explanation of
local cleanup candidates. It never deletes branches, fetches, switches the
checkout, or infers provider safety. Add `--merged-prs` for fresh repository,
base and exact head evidence across merge strategies and worktree retirement
previews. Use `--base` to select the local base when
the cached `origin/HEAD` default is unsuitable. Review defaults to 30 local
branches. Use `--all` to review every branch or set `--limit` to any positive
number to set a smaller review scope.

Use `branches cleanup apply --all --local --dry-run --format json` to inspect
every local branch and preview cleanup for eligible branches and linked
worktrees. For a branches-only request, use
`gha branches cleanup apply --all --local-branches-only --dry-run --format json`
when the installed build advertises `--local-branches-only` in apply help or
capabilities. This keeps linked worktrees and their checked-out branches. With
an older build, review the bulk preview and pass only the eligible branch names
that have no linked checkout to a named `--local` preview. The bulk
`--all --local` command includes eligible worktrees.

Review and apply accept `--before YYYY-MM-DD` to retain branches whose local tip committer date
falls on or after that date in the process timezone. Unreadable tip dates also
retain the branch when a cutoff is supplied. Historical merged-PR evidence
continues to work after GitHub automatically deletes origin branches. Optional
origin cleanup reports an already-deleted ref as absent without requiring its
unavailable protection signal. Each pending branch is revalidated separately.

Use `branches cleanup apply <branch...> --local --dry-run --format json` for a
selected cleanup plan; `--origin` selects origin refs as well. Select each linked
checkout explicitly with `--worktree`. Normal cleanup requires fresh merged-PR
evidence and retains unpublished work and dirty, untracked or ignored files.

`--force <branch>` applies only to that selected name and can discard its
unmerged commits and files in its selected linked worktree. Bulk force still
requires an explicit `--worktree` path for that branch; it never forces all
worktrees. Review the complete
dry-run and obtain explicit confirmation from the user or supervising agent
before supplying the requested exact branch name on stdin. Never automatically
answer force prompts. Every forced branch needs confirmation before any writes;
dry-run does not prompt. Default/base branches, primary/current checkouts, locks,
in-progress operations and origin policy remain protected. Inspect per-effect
states and recovery guidance after any failure before retrying.

## PR checkout, resume and retirement

For new development, use `worktree add` for the isolated branch, publish commits,
then `pr create`. For an existing PR, use `pr checkout <number> --worktree <path>`.
It combines review readiness, local safety and a fork-aware push destination.
Repeat the same command to resume; keep any custom `--branch` selection.
It preserves local edits and commits without resetting or synchronizing them.
Do not create a second PR to update the existing one.

Preview the exact explicit target before an authorized mutation:

```text
gha pr checkout 42 --worktree ../gha-pr-42 --dry-run --format json
gha pr checkout 42 --worktree ../gha-pr-42 --format json
gha pr retire 42 --worktree ../gha-pr-42 --dry-run --format json
```

Checkout reports create/resume, exact path and branch, review availability,
local comparison and each effect. A preview never fetches or writes. Default
execution fetches the PR ref only if creating a local branch; it never switches
the source checkout. `--repo` must match the checkout's fetch origin; `--path`
selects that checkout. Relative worktree paths resolve from its root.

After committing, review `push.repository`, `push.url` and `push.refspec` before
an explicitly authorized push to update the existing PR. A fork can have a
different repository name. Do not assume origin is the push destination, fork
push permission, or an upstream. `push.state: unavailable` requires inspection.

Retirement returns keep/remove with reasons. It removes only an eligible closed
or merged PR's clean linked checkout, retains its branch and never forces
removal. Open PRs, dirty/ignored content, commits absent from the published PR
head, shallow/unknown history, hidden-change index flags, in-progress Git
operations and protected checkouts stay. An explained keep exits 0.
Execution failures can retain partial results on stdout with diagnostics on
stderr and a nonzero exit; inspect the effects before retrying.

## Git worktrees

Use `gha worktrees --format json` to inspect all registered worktrees for the
selected checkout. The inventory reports branch or detached state, checkout
status, locks, prunable entries, and whether each path is the main or selected
worktree. `--path` can select any checkout in that worktree set.

Add and remove operations execute by default after safety preflight;
`--dry-run` previews without writing. `worktree add` takes an explicit local
`--branch`; use `--new-branch` to create it, with optional `--from` to choose
its start point. Removal accepts only a registered, clean, unlocked linked
worktree other than the selected checkout and has no force option. Branch
deletion checks all worktrees, and cleanup candidates exclude branches that
remain checked out elsewhere.

```text
gha worktrees --path . --format json
gha worktree add ../gha-feature --branch feature/example --new-branch --from main --dry-run --path .
gha worktree add ../gha-feature --branch feature/example --new-branch --from main --path .
gha worktree remove ../gha-feature --dry-run --path .
gha worktree remove ../gha-feature --path .
```

For GitHub-backed inspection, use the command that owns the workflow:

```text
gha prs --format json
gha review 123 --format json
gha releases --format json
gha release create-notes --since 2026-09-01 --format json
gha release publish 1.2.3 --dry-run --format json
gha release status v1.2.3 --repo owner/repo --format json
gha release assets v1.2.3 --repo owner/repo --format json
gha release verify v1.2.3 --repo owner/repo --output-dir ./verified-release --dry-run --format json
```

`prs` is the bounded listing workflow, including `--queue`, `--assigned`, and
`--mine`; use `review <number>` for one decision-ready pull-request summary.
`releases` is a bounded listing of published releases that excludes drafts;
use direct `gh release` commands for provider-specific or unbounded release
operations. `release create-notes` is read-only and does not publish a GitHub
release. `gha release show` is a future roadmap item, not a command in the
current capability inventory.

`gha release publish <version>` is the guarded tag workflow. It requires a
clean checkout at the provider default-branch tip, passing CI checks, no local
or origin tag collision, provider push permission, and a matching committed
GitHub Actions tag trigger. Use `--workflow` when multiple workflows match the
tag. If that workflow declares `GHA_RELEASE_NOTES_DIR`, GHA also requires a
committed, nonempty `<directory>/<tag>.md` file without `REPLACE_ME` template
tokens. For this repository, use `docs/releases/TEMPLATE.md` to prepare the
versioned notes before tagging. Review `--dry-run` output first; omit `--dry-run` to publish after reviewing
the plan. Its result
separates the local tag, origin push, and release workflow observation.
`triggered` is not the same as a completed GitHub Release; `unavailable` means
the Actions run has not been verified.

After publication, use `gha release status <tag> --repo owner/repo --format json`
to read the exact remote tag commit, matching workflow run and attempt, and
hosted release availability. Add `--wait --timeout 10m` for bounded follow-up.
Use `--workflow .github/workflows/release.yml` when multiple workflows match.
This command is read-only. A successful workflow without a hosted release
reports `succeeded`; it reports `published` only after both are observed.

GHA uses `GHA_GITHUB_TOKEN` when set. Otherwise, it automatically tries
`gh auth token` when the GitHub CLI is installed; with neither credential,
public API requests remain unauthenticated. For private API access and the full
command surface, a fine-grained token must be restricted to the target
repositories and grant `Contents: read`, `Pull requests: write`, `Checks: read`,
`Actions: read`, and `Issues: read`. `Pull requests: write` is required for
`gha pr create`; Git branch publication authenticates through the
checkout remote instead. Never print, persist, overwrite, or commit tokens. If
the API request fails for lack of access, report that authentication or
repository permission is required.

## Validate GHA changes

When the target repository is GHA, rebuild after changing a command contract,
exercise the affected command in JSON and text modes, and run the relevant Go
tests. Keep unsupported optional signals as `unavailable`; do not make
automation infer facts from terminal text.

For branch writes, first run the exact command with `--dry-run`. Only perform
the real mutation when the current task explicitly authorizes it and the
explicit target matches the reviewed plan. Commands execute by default;
`--dry-run` previews them. Do not add obsolete confirmation flags.

## Developing GHA: architecture before publication

This section applies when developing the GHA repository, not when using GHA
in other projects. Before pushing a change that includes `.groma/` records or
architecture-relevant production source, run `make architecture-refresh`,
review the affected map and `.groma` diff, and correct ownership, descriptions,
relationships, and flows through Groma's CLI where needed. A stable scan proves
source-evidence freshness, not that the architectural explanation is accurate.
Commit reviewed architecture updates together, then run `make architecture-check`
on the committed result before pushing. Do not silently commit or push scanner
output, and keep task progress out of repeated auto-commits.

For branches published directly to `Raithlin/gha`, use `make pr-dry-run` then
`make pr`, setting `PR_TITLE` and optional `PR_BODY_FILE` and `PR_BASE`.
For fork contributions, follow the same architecture review and check sequence,
then open the upstream PR through GitHub or `gh` with an explicit fork head;
see `docs/development.md`. The helper rejects fork origins rather than creating
a PR against the fork. The repository helper requires clean,
reviewed records and an exact match between the local commit and live origin
branch. These targets wrap GHA locally; they are not additional public GHA
commands or requirements for other repositories. See `docs/development.md` in
the GHA checkout for the complete workflow and tooling versions.
