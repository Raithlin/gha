package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/raithlin/gha/pkg/model"
)

// PRCompletion renders the planned effects and independently observed results.
func PRCompletion(writer io.Writer, format Format, result *model.PRCompletion) error {
	if format != Text {
		return structured(writer, format, result)
	}
	target := result.Target
	lines := []string{
		fmt.Sprintf("PR %s #%d", target.Repository, target.Number),
		"Expected base: " + target.Base,
		"Reviewed head: " + target.HeadSHA,
		"Method: " + target.Method,
		"Merge: " + result.MergeState,
		"Submission: " + result.SubmissionState,
		"Retirement: " + result.RetirementState,
	}
	if result.MergeCommit != "" {
		lines = append(lines, "Merge commit: "+result.MergeCommit)
	}
	if result.CleanupOnly {
		lines = append(lines, "Cleanup only")
	}
	if result.WorktreePath != "" {
		path := result.WorktreePath
		if result.Retirement != nil {
			path = result.Retirement.Path
		}
		lines = append(lines, "Source checkout: "+result.SourceCheckout, "Worktree: "+path, "Local branch effect: retained")
	}
	if result.Retirement != nil {
		for _, reason := range result.Retirement.Reasons {
			lines = append(lines, "Retirement reason: "+reason)
		}
	}
	for _, signal := range result.Evidence {
		lines = append(lines, fmt.Sprintf("%s [%s, %s]: %s", signal.Input, signal.State, signal.Freshness, signal.Detail))
	}
	if result.DryRun {
		lines = append(lines, "Dry run: provider and local inspection only.")
	}
	lines = append(lines, "Next: "+result.Next)
	for index, line := range lines {
		lines[index] = sanitizeTerminal(line)
	}
	_, err := fmt.Fprintln(writer, strings.Join(lines, "\n"))
	return err
}
