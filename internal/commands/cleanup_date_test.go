package commands

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/raithlin/gha/internal/branch"
	"github.com/raithlin/gha/internal/git"
	"github.com/raithlin/gha/pkg/model"
	"github.com/stretchr/testify/require"
)

func datedCleanupCommit(t *testing.T, root, date string) string {
	t.Helper()
	t.Setenv("GIT_AUTHOR_DATE", "2026-06-01T00:00:00Z")
	t.Setenv("GIT_COMMITTER_DATE", date)
	runCommandGit(t, root, "commit", "--allow-empty", "-m", date)
	return strings.TrimSpace(runCommandGit(t, root, "rev-parse", "HEAD"))
}

func useCleanupTestTimezone(t *testing.T, zone *time.Location) {
	t.Helper()
	previous := time.Local
	t.Cleanup(func() { time.Local = previous })
	time.Local = zone
}

func TestCleanupReviewBeforeUsesExactTipCommitterInstant(t *testing.T) {
	useCleanupTestTimezone(t, time.FixedZone("UTC+02", 2*60*60))
	root, _ := cleanupApplyFixture(t)
	older := datedCleanupCommit(t, root, "2026-06-07T23:59:59+02:00")
	runCommandGit(t, root, "branch", "older", older)
	boundary := datedCleanupCommit(t, root, "2026-06-07T18:00:00-04:00")
	runCommandGit(t, root, "branch", "boundary", boundary)
	recent := datedCleanupCommit(t, root, "2026-06-07T22:00:01Z")
	runCommandGit(t, root, "branch", "recent", recent)
	cmd := newBranchesCmd(branch.NewService(git.NewBranchLister(root)))
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"cleanup", "--path", root, "--base", "main", "--before", "2026-06-08", "--format", "json"})
	require.NoError(t, cmd.Execute())
	var review model.BranchCleanup
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &review))
	require.Len(t, review.Candidates, 1)
	require.Equal(t, "older", review.Candidates[0].Name)
	for _, name := range []string{"boundary", "recent"} {
		require.Equal(t, "tip_at_or_after_cutoff", cleanupEntry(&review, name).Reason)
	}
}

func TestCleanupApplyBeforeRetainsExcludedBranchesAndWorktrees(t *testing.T) {
	useCleanupTestTimezone(t, time.FixedZone("UTC+02", 2*60*60))
	root, base := cleanupApplyFixture(t)
	old := datedCleanupCommit(t, root, "2026-06-07T21:59:59Z")
	runCommandGit(t, root, "branch", "-f", "topic", old)
	base.pr.Head.SHA = old
	p := &bulkCleanupProvider{cleanupApplyProvider: base, records: map[string]*model.PullRequest{"topic": base.pr}}
	p.addBranch(t, root, "open", 8)
	p.records["open"].State = "open"
	p.addBranch(t, root, "recent", 9)
	boundary := datedCleanupCommit(t, root, "2026-06-07T22:00:00Z")
	runCommandGit(t, root, "branch", "-f", "recent", boundary)
	p.records["recent"].Head.SHA = boundary
	linked := filepath.Join(t.TempDir(), "linked")
	runCommandGit(t, root, "worktree", "add", linked, "recent")
	refs := runCommandGit(t, root, "show-ref")

	for _, invalid := range []string{"", "2026-6-08", "2026-02-30", "2026-06-07T22:00:00Z"} {
		_, err := runBulkCleanup(t, root, p, "--all", "--local", "--before", invalid)
		require.ErrorContains(t, err, "YYYY-MM-DD")
	}
	empty, err := runBulkCleanup(t, root, p, "--all", "--local", "--before", "2026-06-07")
	require.NoError(t, err)
	for _, entry := range empty.Results {
		require.Equal(t, "retained", entry.State)
	}
	plan, err := runBulkCleanup(t, root, p, "--all", "--local", "--before", "2026-06-08", "--dry-run")
	require.NoError(t, err)
	require.Equal(t, "planned", bulkResult(t, plan, "topic").Local)
	require.Equal(t, "pr_not_merged", bulkResult(t, plan, "open").Reason)
	require.Equal(t, "tip_at_or_after_cutoff", bulkResult(t, plan, "recent").Reason)
	require.Equal(t, refs, runCommandGit(t, root, "show-ref"))

	result, err := runBulkCleanup(t, root, p, "--all", "--local", "--before", "2026-06-08")
	require.NoError(t, err)
	require.Equal(t, "completed", bulkResult(t, result, "topic").Local)
	require.Equal(t, "retained", bulkResult(t, result, "open").Local)
	require.Equal(t, "retained", bulkResult(t, result, "recent").Local)
	require.DirExists(t, linked)

	forced, err := runBulkCleanup(t, root, p, "recent", "--local", "--worktree", linked, "--force", "recent", "--before", "2026-06-08")
	require.NoError(t, err)
	require.Equal(t, "retained", bulkResult(t, forced, "recent").Worktree)
	require.DirExists(t, linked)
}

func TestCleanupBeforeRetainsUnreadableTipDate(t *testing.T) {
	root, base := cleanupApplyFixture(t)
	sha := base.pr.Head.SHA
	object := filepath.Join(root, ".git", "objects", sha[:2], sha[2:])
	require.NoError(t, os.Rename(object, filepath.Join(t.TempDir(), "object")))
	p := &bulkCleanupProvider{cleanupApplyProvider: base, records: map[string]*model.PullRequest{"topic": base.pr}}
	result, err := runBulkCleanup(t, root, p, "topic", "--local", "--force", "topic", "--before", "2026-06-08")
	require.NoError(t, err)
	require.Equal(t, "tip_committer_date_unavailable", bulkResult(t, result, "topic").Reason)
	require.Equal(t, "retained", bulkResult(t, result, "topic").Local)
}
