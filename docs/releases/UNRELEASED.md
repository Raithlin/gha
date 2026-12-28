# Draft notes for the next release

## Upgrade guidance

Bulk branch cleanup now offers two explicit modes.

- **Keep linked worktrees.** Use `gha branches cleanup apply --all --local-branches-only --dry-run` to preview deletion of eligible local branch refs. Branches checked out in linked worktrees stay. The flag already selects local refs, so you can replace `--local` with `--local-branches-only` in a bulk command when that is what you want. It cannot be combined with `--origin` or `--worktree`.
- **Include eligible linked worktrees.** Continue using `gha branches cleanup apply --all --local --dry-run` to preview the existing coordinated cleanup. Existing `--local` commands and scripts require no changes.

Both modes preview with `--dry-run` and revalidate the selected branches before applying changes. See the [branch cleanup guide](../command-guide.md#clean-up-all-local-branches-in-one-operation).
