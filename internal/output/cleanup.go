package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/raithlin/gha/pkg/model"
)

// CleanupExecution renders observed effects from an explicitly selected cleanup.
func CleanupExecution(writer io.Writer, format Format, result *model.CleanupExecution) error {
	if format != Text {
		return structured(writer, format, result)
	}
	if result.Selection != "" {
		selection := sanitizeTerminal(result.Selection)
		if result.LocalBranchesOnly {
			selection += " (local branches only)"
		}
		if _, err := fmt.Fprintf(writer, "Cleanup selection: %s (dry run: %t)\n", selection, result.DryRun); err != nil {
			return err
		}
	}
	for _, entry := range result.Results {
		if _, err := fmt.Fprintf(writer, "%s: %s (forced: %t)\n  local: %s; origin: %s; worktree: %s\n  %s\n", sanitizeTerminal(entry.Name), sanitizeTerminal(entry.State), entry.Forced, sanitizeTerminal(entry.Local), sanitizeTerminal(entry.Origin), sanitizeTerminal(entry.Worktree), sanitizeTerminal(entry.Reason)); err != nil {
			return err
		}
		if entry.Forced {
			if _, err := fmt.Fprintf(writer, "  tips: local %s; origin %s\n", sanitizeTerminal(entry.SHA), sanitizeTerminal(entry.OriginSHA)); err != nil {
				return err
			}
		}
		if entry.WorktreePath != "" {
			if _, err := fmt.Fprintf(writer, "  worktree path: %s\n", sanitizeTerminal(entry.WorktreePath)); err != nil {
				return err
			}
		}
		if err := writeCleanupEvidence(writer, entry.Evidence, entry.CleanupExplanation); err != nil {
			return err
		}
		if entry.Recovery != "" {
			if _, err := fmt.Fprintf(writer, "  recovery: %s\n", sanitizeTerminal(entry.Recovery)); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeCleanupEvidence(writer io.Writer, evidence *model.CleanupMergeEvidence, explanation *model.CleanupExplanation) error {
	var report strings.Builder
	if evidence != nil {
		identity := evidence.Repository.String()
		if evidence.PullRequest != nil {
			identity += fmt.Sprintf("#%d", evidence.PullRequest.Number)
		}
		fmt.Fprintf(&report, "    PR evidence: %s, %s, %s\n    %s\n", sanitizeTerminal(identity), sanitizeTerminal(evidence.State), sanitizeTerminal(evidence.Reason), sanitizeTerminal(evidence.Message))
		if evidence.ObservedAt != "" {
			fmt.Fprintf(&report, "    Observed: %s\n", sanitizeTerminal(evidence.ObservedAt))
		}
		if evidence.RelatedPRSearch != "" {
			fmt.Fprintf(&report, "    Alternate-head search: %s\n", strings.ReplaceAll(evidence.RelatedPRSearch, "_", " "))
		}
		for _, pr := range evidence.RelatedPRs {
			fmt.Fprintf(&report, "    Related PR #%d: %s at %s (%s)\n", pr.Number, pr.HeadRef, pr.HeadSHA, strings.ReplaceAll(pr.Relation, "_", " "))
		}
	}
	if explanation != nil {
		writeCleanupHistory(&report, "Local", explanation.LocalHistory)
		writeCleanupHistory(&report, "Local", explanation.PRHistory)
		writeCleanupHistory(&report, "Origin", explanation.OriginHistory)
		writeCleanupWorktree(&report, explanation.WorktreeStatus)
		if explanation.NextStep != "" {
			fmt.Fprintf(&report, "    Next: %s\n", explanation.NextStep)
		}
	}
	if report.Len() == 0 {
		return nil
	}
	// Sanitise external data without removing the renderer's line breaks.
	for _, line := range strings.Split(strings.TrimSuffix(report.String(), "\n"), "\n") {
		if _, err := fmt.Fprintln(writer, sanitizeTerminal(line)); err != nil {
			return err
		}
	}
	return nil
}

func writeCleanupHistory(report *strings.Builder, target string, history *model.CleanupHistory) {
	if history == nil {
		return
	}
	comparison := sanitizeTerminal(history.ComparedWith)
	if history.ComparisonSHA != "" {
		comparison += " at " + sanitizeTerminal(history.ComparisonSHA)
	}
	fmt.Fprintf(report, "    %s history against %s: %s\n", target, comparison, strings.ReplaceAll(history.State, "_", " "))
	for _, commit := range history.Commits {
		fmt.Fprintf(report, "      Commit outside comparison: %s\n", commit)
	}
	if history.Truncated {
		fmt.Fprintln(report, "      Additional commits omitted.")
	}
}

func writeCleanupWorktree(report *strings.Builder, content *model.CleanupWorktreeContent) {
	if content == nil {
		return
	}
	fmt.Fprintf(report, "    Worktree content at %q: %s\n", content.Path, content.State)
	if content.State == "local" && len(content.Files) == 0 {
		fmt.Fprintln(report, "      No changed, untracked or ignored paths found.")
	}
	for _, file := range content.Files {
		fmt.Fprintf(report, "      %s %q", file.Kind, file.Path)
		if file.PreviousPath != "" {
			fmt.Fprintf(report, " (previously %q)", file.PreviousPath)
		}
		fmt.Fprintln(report)
	}
	if content.Truncated {
		fmt.Fprintln(report, "      Additional paths omitted.")
	}
}
