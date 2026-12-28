package git

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/raithlin/gha/pkg/model"
)

// Cleanup returns a bounded, read-only review of local cleanup candidates.
// A candidate's tip must be reachable from the selected base; it is not an
// provider-derived classification. An optional cutoff also requires a local
// tip committer date before the selected local calendar day.
func (l *BranchLister) Cleanup(ctx context.Context, base string, limit int) (*model.BranchCleanup, error) {
	if limit < 1 {
		return nil, fmt.Errorf("limit must be at least 1")
	}
	resolvedBase, err := l.cleanupBase(ctx, base)
	if err != nil {
		return nil, err
	}
	current, err := l.run(ctx, "branch", "--show-current")
	if err != nil {
		return nil, fmt.Errorf("read current branch: %w", err)
	}
	var local listedBranches
	if l.cleanupSelection != nil {
		local, err = l.selectedCleanupBranches(ctx, strings.TrimSpace(current), limit)
	} else {
		local, err = l.listLocal(ctx, strings.TrimSpace(current), limit)
	}
	if err != nil {
		return nil, err
	}
	worktreePaths, err := NewWorktreeService(l.workdir).branchPaths(ctx)
	if err != nil {
		return nil, fmt.Errorf("inspect branch checkouts across worktrees: %w", err)
	}
	cleanup := &model.BranchCleanup{
		SchemaVersion: model.BranchCleanupSchemaVersion,
		Rule:          "tip_reachable_from_base",
		Base:          resolvedBase,
		Limit:         limit,
		Truncated:     local.truncated,
		Candidates:    make([]*model.BranchCleanupCandidate, 0),
		Excluded:      make([]*model.BranchCleanupCandidate, 0),
	}
	for _, branch := range local.branches {
		candidate := &model.BranchCleanupCandidate{Name: branch.Name, Local: branch, CleanupExplanation: &model.CleanupExplanation{}}
		if path := worktreePaths[branch.Name]; path != "" {
			candidate.WorktreeStatus = cleanupWorktreeContent(ctx, path)
		}
		switch {
		case branch.Name == resolvedBase:
			candidate.Reason = "base_branch"
			cleanup.Excluded = append(cleanup.Excluded, candidate)
		case branch.Current:
			candidate.Reason = "current_branch"
			cleanup.Excluded = append(cleanup.Excluded, candidate)
		case l.excludedByCleanupDate(ctx, candidate):
			candidate.WorktreePath = worktreePaths[branch.Name]
			cleanup.Excluded = append(cleanup.Excluded, candidate)
		case worktreePaths[branch.Name] != "":
			candidate.Reason = "checked_out_in_worktree"
			candidate.WorktreePath = worktreePaths[branch.Name]
			cleanup.Excluded = append(cleanup.Excluded, candidate)
		default:
			reachable, err := l.isAncestor(ctx, branch.Name, resolvedBase)
			if err != nil {
				return nil, fmt.Errorf("compare branch %q to base %q: %w", branch.Name, resolvedBase, err)
			}
			if reachable {
				candidate.Reason = "tip_reachable_from_base"
				cleanup.Candidates = append(cleanup.Candidates, candidate)
			} else {
				candidate.Reason = "not_reachable_from_base"
				cleanup.Excluded = append(cleanup.Excluded, candidate)
			}
		}
	}
	return cleanup, nil
}

// CleanupBranchNames returns the complete snapshot of local branch names.
func (l *BranchLister) CleanupBranchNames(ctx context.Context) ([]string, error) {
	output, err := l.run(ctx, "for-each-ref", "--format=%(refname:lstrip=2)", "refs/heads")
	if err != nil {
		return nil, fmt.Errorf("enumerate local branches for cleanup: %w", err)
	}
	return lines(output), nil
}

// WithCleanupSelection binds cleanup inspection to explicit local names rather
// than the first inventory page. Other branch workflows retain their behavior.
func (l *BranchLister) WithCleanupSelection(names []string) *BranchLister {
	selected := *l
	selected.cleanupSelection = append([]string{}, names...)
	return &selected
}

// WithCleanupBefore adds an optional exclusive calendar-date cutoff to cleanup inspection.
func (l *BranchLister) WithCleanupBefore(before *time.Time) *BranchLister {
	filtered := *l
	filtered.cleanupBefore = before
	return &filtered
}

func (l *BranchLister) excludedByCleanupDate(ctx context.Context, candidate *model.BranchCleanupCandidate) bool {
	if l.cleanupBefore == nil {
		return false
	}
	// Read the exact inspected object without letting replacement refs or a
	// partial clone fetch provide different evidence.
	cmd := exec.CommandContext(ctx, "git", "--no-replace-objects", "show", "-s", "--no-notes", "--no-show-signature", "--format=%ct", candidate.Local.SHA, "--")
	cmd.Dir = l.workdir
	cmd.Env = append(cmd.Environ(), "GIT_NO_LAZY_FETCH=1")
	output, err := cmd.Output()
	seconds, parseErr := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
	if err != nil || parseErr != nil {
		candidate.Reason = model.CleanupTipDateUnavailable
		return true
	}
	// Compare calendar dates even in zones where a clock change skips midnight.
	year, month, day := time.Unix(seconds, 0).In(time.Local).Date()
	localDate := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if localDate.Before(*l.cleanupBefore) {
		return false
	}
	candidate.Reason = model.CleanupTipAtOrAfterCutoff
	return true
}

func (l *BranchLister) selectedCleanupBranches(ctx context.Context, current string, limit int) (listedBranches, error) {
	result := listedBranches{branches: []*model.Branch{}}
	if len(l.cleanupSelection) > limit {
		return result, fmt.Errorf("selected branches exceed --limit")
	}
	seen := map[string]bool{}
	for _, name := range l.cleanupSelection {
		if seen[name] {
			return result, fmt.Errorf("branch %q was selected more than once", name)
		}
		seen[name] = true
		if err := NewBranchWriter(l.workdir).validateName(ctx, name); err != nil {
			return result, err
		}
		entry, err := l.inspectLocal(ctx, name, current)
		if err != nil {
			return result, err
		}
		if entry == nil {
			return result, fmt.Errorf("selected branch %q does not exist locally", name)
		}
		result.branches = append(result.branches, entry)
	}
	return result, nil
}

func (l *BranchLister) cleanupBase(ctx context.Context, base string) (string, error) {
	base = strings.TrimSpace(base)
	if base == "" {
		output, err := l.run(ctx, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
		if err != nil {
			return "", fmt.Errorf("resolve cleanup base from cached origin/HEAD: %w; pass --base <branch> to select a local base", err)
		}
		base = strings.TrimPrefix(strings.TrimSpace(output), "origin/")
	}
	if base == "" {
		return "", fmt.Errorf("cleanup base is empty; pass --base <branch>")
	}
	if _, err := l.run(ctx, "show-ref", "--verify", "--quiet", "refs/heads/"+base); err != nil {
		return "", fmt.Errorf("cleanup base %q is not a local branch", base)
	}
	return base, nil
}

func (l *BranchLister) isAncestor(ctx context.Context, ancestor, descendant string) (bool, error) {
	command := exec.CommandContext(ctx, "git", "merge-base", "--is-ancestor", "refs/heads/"+ancestor, "refs/heads/"+descendant)
	command.Dir = l.workdir
	output, err := command.CombinedOutput()
	if err == nil {
		return true, nil
	}
	if exitError, ok := err.(*exec.ExitError); ok && exitError.ExitCode() == 1 {
		return false, nil
	}
	diagnostic := strings.TrimSpace(string(output))
	if diagnostic == "" {
		return false, err
	}
	return false, fmt.Errorf("%w: %s", err, diagnostic)
}

// PlanCleanupWorktree reuses PR retirement safety without fetching or writing.
// A caller must first bind fresh merged-PR evidence to the local branch tip.
func (l *BranchLister) PlanCleanupWorktree(ctx context.Context, path, branch string, repository model.RepositoryRef, pr *model.PullRequest) (*model.PRWorktree, error) {
	return NewWorktreeService(l.workdir).PRWorktree(ctx, PRWorktreeOptions{
		Operation: "retire", Path: path, Branch: branch,
		Repository: repository, PullRequest: pr, DryRun: true,
	})
}
