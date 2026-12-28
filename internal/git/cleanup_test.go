package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raithlin/gha/pkg/model"
)

func TestBranchListerCleanupUsesCachedOriginDefaultWhenBaseIsOmitted(t *testing.T) {
	workdir := t.TempDir()
	runGit(t, workdir, "init", "-b", "main")
	runGit(t, workdir, "config", "user.email", "test@example.com")
	runGit(t, workdir, "config", "user.name", "Test User")
	runGit(t, workdir, "commit", "--allow-empty", "-m", "initial")
	mainSHA := strings.TrimSpace(runGit(t, workdir, "rev-parse", "main"))
	runGit(t, workdir, "branch", "feature/merged")
	runGit(t, workdir, "remote", "add", "origin", "https://example.com/acme/project.git")
	runGit(t, workdir, "update-ref", "refs/remotes/origin/main", mainSHA)
	runGit(t, workdir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")

	cleanup, err := NewBranchLister(workdir).Cleanup(context.Background(), "", 30)

	require.NoError(t, err)
	assert.Equal(t, "main", cleanup.Base)
	require.Len(t, cleanup.Candidates, 1)
	assert.Equal(t, "feature/merged", cleanup.Candidates[0].Name)
}

func TestBranchListerCleanupClassifiesBaseCurrentAndUnmergedBranches(t *testing.T) {
	workdir := t.TempDir()
	runGit(t, workdir, "init", "-b", "main")
	runGit(t, workdir, "config", "user.email", "test@example.com")
	runGit(t, workdir, "config", "user.name", "Test User")
	runGit(t, workdir, "commit", "--allow-empty", "-m", "initial")
	runGit(t, workdir, "branch", "merged")
	runGit(t, workdir, "checkout", "-b", "active")
	runGit(t, workdir, "commit", "--allow-empty", "-m", "active")
	runGit(t, workdir, "checkout", "main")
	runGit(t, workdir, "checkout", "-b", "current")

	cleanup, err := NewBranchLister(workdir).Cleanup(context.Background(), "main", 30)
	require.NoError(t, err)
	assert.Equal(t, []string{"merged"}, []string{cleanup.Candidates[0].Name})
	assert.Len(t, cleanup.Excluded, 3)
	assert.Contains(t, []string{cleanup.Excluded[0].Reason, cleanup.Excluded[1].Reason, cleanup.Excluded[2].Reason}, "base_branch")
	assert.Contains(t, []string{cleanup.Excluded[0].Reason, cleanup.Excluded[1].Reason, cleanup.Excluded[2].Reason}, "current_branch")
	assert.Contains(t, []string{cleanup.Excluded[0].Reason, cleanup.Excluded[1].Reason, cleanup.Excluded[2].Reason}, "not_reachable_from_base")
}

func TestBranchListerCleanupValidatesLimitsAndBase(t *testing.T) {
	workdir := t.TempDir()
	runGit(t, workdir, "init", "-b", "main")
	for _, limit := range []int{0, -1} {
		_, err := NewBranchLister(workdir).Cleanup(context.Background(), "main", limit)
		assert.ErrorContains(t, err, "limit must be at least 1")
	}
	_, err := NewBranchLister(workdir).Cleanup(context.Background(), "missing", 1)
	assert.ErrorContains(t, err, "is not a local branch")
	_, err = NewBranchLister(workdir).Cleanup(context.Background(), "", 1)
	assert.ErrorContains(t, err, "resolve cleanup base")
}

func TestBranchListerCleanupExcludesBranchesCheckedOutInLinkedWorktrees(t *testing.T) {
	workdir := t.TempDir()
	runGit(t, workdir, "init", "--quiet", "-b", "main", workdir)
	runGit(t, workdir, "config", "user.email", "test@example.com")
	runGit(t, workdir, "config", "user.name", "Test User")
	runGit(t, workdir, "commit", "--quiet", "--allow-empty", "-m", "initial")
	runGit(t, workdir, "branch", "feature/checked-out")
	linked := filepath.Join(t.TempDir(), "linked")
	runGit(t, workdir, "worktree", "add", "--quiet", linked, "feature/checked-out")

	cleanup, err := NewBranchLister(workdir).Cleanup(context.Background(), "main", 30)
	require.NoError(t, err)
	assert.Empty(t, cleanup.Candidates)
	require.Len(t, cleanup.Excluded, 2)
	var checkedOut *model.BranchCleanupCandidate
	for _, candidate := range cleanup.Excluded {
		if candidate.Name == "feature/checked-out" {
			checkedOut = candidate
		}
	}
	require.NotNil(t, checkedOut)
	assert.Equal(t, "checked_out_in_worktree", checkedOut.Reason)
	assert.Equal(t, linked, checkedOut.WorktreePath)
}

func TestCleanupExplicitSelectionDoesNotDependOnInventoryPage(t *testing.T) {
	root := t.TempDir()
	runGit(t, root, "init", "-b", "main")
	runGit(t, root, "config", "user.name", "Test")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "commit", "--allow-empty", "-m", "initial")
	runGit(t, root, "branch", "aaa")
	runGit(t, root, "branch", "zzz")
	result, err := NewBranchLister(root).WithCleanupSelection([]string{"zzz"}).Cleanup(context.Background(), "main", 1)
	require.NoError(t, err)
	require.Len(t, result.Candidates, 1)
	require.Equal(t, "zzz", result.Candidates[0].Name)
	require.False(t, result.Truncated)
	for _, names := range [][]string{{"missing"}, {"bad name"}, {"zzz", "zzz"}} {
		_, err = NewBranchLister(root).WithCleanupSelection(names).Cleanup(context.Background(), "main", 2)
		require.Error(t, err)
	}
	_, err = NewBranchLister(root).WithCleanupSelection([]string{"aaa", "zzz"}).Cleanup(context.Background(), "main", 1)
	require.ErrorContains(t, err, "exceed")
}

func TestCleanupBranchNamesReadsOnlyLocalRefs(t *testing.T) {
	root := t.TempDir()
	lister := NewBranchLister(root)
	_, err := lister.CleanupBranchNames(context.Background())
	require.ErrorContains(t, err, "enumerate local branches for cleanup")
	runGit(t, root, "init", "-b", "main")
	names, err := lister.CleanupBranchNames(context.Background())
	require.NoError(t, err)
	require.Empty(t, names)

	runGit(t, root, "config", "user.name", "Test")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "commit", "--allow-empty", "-m", "initial")
	runGit(t, root, "tag", "topic/nested")
	runGit(t, root, "update-ref", "refs/remotes/origin/remote-only", "HEAD")
	runGit(t, root, "switch", "-c", "topic/nested", "--track", "main")
	runGit(t, root, "commit", "--allow-empty", "-m", "branch-only commit")
	names, err = lister.CleanupBranchNames(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{"main", "topic/nested"}, names)

	inspection, err := lister.Inspect(context.Background(), "topic/nested")
	require.NoError(t, err)
	require.NotNil(t, inspection.Local.Ahead)
	require.Equal(t, 1, *inspection.Local.Ahead)
}

func TestCleanupDateFilterHandlesSkippedMidnightAndMissingObject(t *testing.T) {
	zone, err := time.LoadLocation("America/Sao_Paulo")
	require.NoError(t, err)
	previous := time.Local
	t.Cleanup(func() { time.Local = previous })
	time.Local = zone

	root := t.TempDir()
	runGit(t, root, "init", "-b", "main")
	runGit(t, root, "config", "user.name", "Test")
	runGit(t, root, "config", "user.email", "test@example.com")
	t.Setenv("GIT_COMMITTER_DATE", "2018-11-04T02:59:59Z")
	runGit(t, root, "commit", "--allow-empty", "-m", "before local date change")
	runGit(t, root, "branch", "older")
	t.Setenv("GIT_COMMITTER_DATE", "2018-11-04T03:00:00Z")
	runGit(t, root, "commit", "--allow-empty", "-m", "after midnight was skipped")
	runGit(t, root, "branch", "boundary")
	runGit(t, root, "checkout", "-b", "missing")
	runGit(t, root, "commit", "--allow-empty", "-m", "tip object to remove")
	sha := strings.TrimSpace(runGit(t, root, "rev-parse", "HEAD"))
	runGit(t, root, "checkout", "main")
	require.NoError(t, os.Remove(filepath.Join(root, ".git", "objects", sha[:2], sha[2:])))

	cutoff := time.Date(2018, time.November, 4, 0, 0, 0, 0, time.UTC)
	result, err := NewBranchLister(root).WithCleanupBefore(&cutoff).Cleanup(context.Background(), "main", 30)
	require.NoError(t, err)
	require.Len(t, result.Candidates, 1)
	assert.Equal(t, "older", result.Candidates[0].Name)
	reasons := map[string]string{}
	for _, entry := range result.Excluded {
		reasons[entry.Name] = entry.Reason
	}
	assert.Equal(t, model.CleanupTipAtOrAfterCutoff, reasons["boundary"])
	assert.Equal(t, model.CleanupTipDateUnavailable, reasons["missing"])
}

func TestCleanupStatusFilesPreserveRenameAndBoundOutput(t *testing.T) {
	input := "R  new name\x00old name\x00?? line\nbreak\x00!! output.bin\x00"
	files, truncated := cleanupStatusFiles(input)
	require.False(t, truncated)
	require.Equal(t, []model.CleanupFile{
		{Path: "new name", PreviousPath: "old name", Kind: "tracked", Status: "R "},
		{Path: "line\nbreak", Kind: "untracked", Status: "??"},
		{Path: "output.bin", Kind: "ignored", Status: "!!"},
	}, files)
	files, truncated = cleanupStatusFiles(strings.Repeat("?? item\x00", cleanupReportLimit+1))
	require.True(t, truncated)
	require.Len(t, files, cleanupReportLimit)
}

func TestCleanupHistoryUsesOnlyAvailableLocalCommits(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.name", "Cleanup Test")
	runGit(t, dir, "config", "user.email", "cleanup@example.com")
	runGit(t, dir, "commit", "--allow-empty", "-m", "base")
	base := strings.TrimSpace(runGit(t, dir, "rev-parse", "HEAD"))
	lister := NewBranchLister(dir)
	require.Equal(t, "same_tip", lister.CleanupHistory(ctx, base, "refs/heads/main", "main").State)
	require.Equal(t, "unavailable", lister.CleanupHistory(ctx, base, strings.Repeat("f", 40), "PR #7").State)
	require.Equal(t, "unavailable", lister.CleanupHistory(ctx, strings.Repeat("f", 40), base, "main").State)
	for range cleanupReportLimit + 1 {
		runGit(t, dir, "commit", "--allow-empty", "-m", "topic")
	}
	head := strings.TrimSpace(runGit(t, dir, "rev-parse", "HEAD"))
	require.Equal(t, "contained", lister.CleanupHistory(ctx, base, head, "PR #7").State)
	history := lister.CleanupHistory(ctx, head, base, "main")
	require.Equal(t, "commits_outside_comparison", history.State)
	require.Equal(t, base, history.ComparisonSHA)
	require.Len(t, history.Commits, cleanupReportLimit)
	require.Equal(t, head, history.Commits[0])
	require.True(t, history.Truncated)

	shallow := filepath.Join(t.TempDir(), "shallow")
	runGit(t, dir, "clone", "--depth=2", "file://"+dir, shallow)
	previous := strings.TrimSpace(runGit(t, shallow, "rev-parse", "HEAD^"))
	require.Equal(t, "unavailable", NewBranchLister(shallow).CleanupHistory(ctx, head, previous, "shallow comparison").State)
	require.Equal(t, "unavailable", cleanupWorktreeContent(ctx, filepath.Join(dir, "missing")).State)
}
