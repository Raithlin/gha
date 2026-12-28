package output

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/raithlin/gha/pkg/model"
	"github.com/stretchr/testify/require"
)

func TestCleanupEvidenceAndWorktreeReasonsRenderTogether(t *testing.T) {
	result := &model.BranchCleanup{Rule: "fresh_merged_pr_head_matches", Base: "main", Candidates: []*model.BranchCleanupCandidate{}, Excluded: []*model.BranchCleanupCandidate{{Name: "topic", Reason: "checked_out_in_worktree", WorktreePath: "/tmp/linked", MergeEvidence: &model.CleanupMergeEvidence{State: "fresh", Reason: "merged_pr_head_matches", Repository: model.RepositoryRef{Owner: "acme", Name: "project"}, PullRequest: &model.PullRequest{Number: 7}, Message: "exact head matches"}, WorktreeRetirement: &model.PRWorktree{Decision: "keep", DryRun: true, Reasons: []string{"ignored files must be kept"}}}}}
	entry := result.Excluded[0]
	entry.MergeEvidence.ObservedAt = "2026-10-28T12:00:00Z"
	entry.MergeEvidence.RelatedPRSearch = "recent_closed_prs"
	entry.MergeEvidence.RelatedPRs = []model.CleanupPRReference{{Number: 8, HeadRef: "alternate", HeadSHA: "abc", Relation: "same_tip_other_branch"}}
	entry.CleanupExplanation = &model.CleanupExplanation{
		NextStep:       "Save local changes.",
		LocalHistory:   &model.CleanupHistory{State: "commits_outside_comparison", ComparedWith: "main", ComparisonSHA: "123", Commits: []string{"abc"}, Truncated: true},
		PRHistory:      &model.CleanupHistory{State: "unavailable", ComparedWith: "PR #7"},
		WorktreeStatus: &model.CleanupWorktreeContent{State: "local", Path: "/tmp/linked", Files: []model.CleanupFile{{Path: "new name", PreviousPath: "old name", Kind: "tracked"}}, Truncated: true},
	}

	var text, jsonOutput bytes.Buffer
	require.NoError(t, BranchCleanup(&text, Text, result))
	require.Contains(t, text.String(), "fresh merged PR")
	require.Contains(t, text.String(), "acme/project#7, fresh")
	require.Contains(t, text.String(), "Worktree retirement preview: keep")
	require.Contains(t, text.String(), "ignored files must be kept")
	for _, expected := range []string{"Observed: 2026-10-28", "Related PR #8", "main at 123", "Commit outside comparison: abc", "Additional commits omitted", `previously "old name"`, "Additional paths omitted", "Next: Save local changes."} {
		require.Contains(t, text.String(), expected)
	}
	require.NoError(t, BranchCleanup(&jsonOutput, JSON, result))
	var decoded model.BranchCleanup
	require.NoError(t, json.Unmarshal(jsonOutput.Bytes(), &decoded))
	require.True(t, decoded.Excluded[0].WorktreeRetirement.DryRun)
	require.Equal(t, 7, decoded.Excluded[0].MergeEvidence.PullRequest.Number)
	probe := &failAfterWriter{failAt: 1000}
	require.NoError(t, BranchCleanup(probe, Text, result))
	for failAt := 1; failAt <= probe.writes; failAt++ {
		writer := &failAfterWriter{failAt: failAt}
		require.Error(t, BranchCleanup(writer, Text, result))
	}
	result.Excluded[0].MergeEvidence.PullRequest = nil
	var unavailable bytes.Buffer
	require.NoError(t, BranchCleanup(&unavailable, Text, result))
	require.Contains(t, unavailable.String(), "acme/project, fresh")
}

func TestCleanupExecutionPreservesEffectsAndRecovery(t *testing.T) {
	result := &model.CleanupExecution{SchemaVersion: model.CleanupExecutionSchemaVersion, Results: []*model.CleanupBranchResult{{Name: "topic", State: "failed", Local: "retained", Origin: "failed", Worktree: "completed", WorktreePath: "/tmp/linked", Forced: true, Reason: "origin changed", Recovery: "recreate checkout from retained local branch"}}}
	result.Results[0].CleanupExplanation = &model.CleanupExplanation{
		OriginHistory:  &model.CleanupHistory{State: "same_tip", ComparedWith: "main"},
		WorktreeStatus: &model.CleanupWorktreeContent{State: "local", Path: "/tmp/linked"},
	}

	var text, jsonOutput bytes.Buffer
	result.Selection = "all"
	result.LocalBranchesOnly = true
	require.NoError(t, CleanupExecution(&text, Text, result))
	require.Contains(t, text.String(), "Cleanup selection: all (local branches only)")
	require.Contains(t, text.String(), "origin: failed")
	require.Contains(t, text.String(), "worktree: completed")
	require.Contains(t, text.String(), "recreate checkout")
	require.Contains(t, text.String(), "Origin history against main: same tip")
	require.Contains(t, text.String(), "No changed, untracked or ignored paths found.")
	require.NoError(t, CleanupExecution(&jsonOutput, JSON, result))
	var decoded model.CleanupExecution
	require.NoError(t, json.Unmarshal(jsonOutput.Bytes(), &decoded))
	require.Equal(t, "retained", decoded.Results[0].Local)
	require.True(t, decoded.LocalBranchesOnly)
	probe := &failAfterWriter{failAt: 100}
	require.NoError(t, CleanupExecution(probe, Text, result))
	for failAt := 1; failAt <= probe.writes; failAt++ {
		require.Error(t, CleanupExecution(&failAfterWriter{failAt: failAt}, Text, result))
	}
}
