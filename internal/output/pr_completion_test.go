package output

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/raithlin/gha/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPRCompletionRendersPartialResults(t *testing.T) {
	result := &model.PRCompletion{
		SchemaVersion: model.PRCompletionSchemaVersion,
		Target: model.PRCompletionTarget{
			Repository: model.RepositoryRef{Owner: "acme", Name: "project"},
			Number:     42, Base: "main", HeadSHA: "reviewed", Method: "squash",
		},
		DryRun: true, CleanupOnly: true, MergeState: "already_merged", MergeCommit: "merged",
		SubmissionState: "not_attempted", RetirementState: "kept", SourceCheckout: ".", WorktreePath: "../linked",
		Retirement: &model.PRWorktree{Path: "/tmp/linked", Reasons: []string{"dirty"}},
		Evidence:   []model.PRCompletionEvidence{{Input: "identity", State: "ready", Freshness: "fresh", Detail: "merged"}},
		Next:       "Clean the checkout before retrying.",
	}
	var output bytes.Buffer
	require.NoError(t, PRCompletion(&output, Text, result))
	for _, line := range []string{
		"PR acme/project #42", "Expected base: main", "Submission: not_attempted", "Reviewed head: reviewed", "Method: squash", "Merge: already_merged",
		"Merge commit: merged", "Retirement: kept", "Worktree: /tmp/linked", "Retirement reason: dirty",
		"identity [ready, fresh]: merged", "Cleanup only", "Dry run:", "Next: Clean the checkout before retrying.",
	} {
		assert.Contains(t, output.String(), line)
	}
	output.Reset()
	require.NoError(t, PRCompletion(&output, JSON, result))
	var decoded model.PRCompletion
	require.NoError(t, json.Unmarshal(output.Bytes(), &decoded))
	assert.Equal(t, result, &decoded)
}
