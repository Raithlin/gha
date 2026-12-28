package git

import (
	"context"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/raithlin/gha/pkg/model"
)

const cleanupReportLimit = 20

// CleanupHistory compares existing local objects without fetching missing history.
func (l *BranchLister) CleanupHistory(ctx context.Context, tip, comparison, label string) *model.CleanupHistory {
	history := &model.CleanupHistory{State: "unavailable", ComparedWith: label}
	sha, err := cleanupReportGit(ctx, l.workdir, "rev-parse", "--verify", "--end-of-options", comparison+"^{commit}")
	if err != nil {
		return history
	}
	history.ComparisonSHA = strings.TrimSpace(sha)
	if tip == history.ComparisonSHA {
		history.State = "same_tip"
		return history
	}
	shallow, err := cleanupReportGit(ctx, l.workdir, "rev-parse", "--is-shallow-repository")
	if err != nil || strings.TrimSpace(shallow) != "false" {
		return history
	}
	output, err := cleanupReportGit(ctx, l.workdir, "rev-list", "--max-count="+strconv.Itoa(cleanupReportLimit+1), history.ComparisonSHA+".."+tip, "--")
	if err != nil {
		return history
	}
	history.Commits = lines(output)
	history.State = "contained"
	if len(history.Commits) > 0 {
		history.State = "commits_outside_comparison"
	}
	if len(history.Commits) > cleanupReportLimit {
		history.Commits = history.Commits[:cleanupReportLimit]
		history.Truncated = true
	}
	return history
}

func cleanupReportGit(ctx context.Context, path string, args ...string) (string, error) {
	command := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "--no-replace-objects", "-c", "core.fsmonitor=false"}, args...)...)
	command.Dir = path
	command.Env = append(command.Environ(), "GIT_NO_LAZY_FETCH=1")
	output, err := command.Output()
	return string(output), err
}

func cleanupWorktreeContent(ctx context.Context, path string) *model.CleanupWorktreeContent {
	content := &model.CleanupWorktreeContent{Path: path, State: "unavailable"}
	top, err := cleanupReportGit(ctx, path, "rev-parse", "--show-toplevel")
	if err != nil || filepath.Clean(strings.TrimSuffix(top, "\n")) != filepath.Clean(path) {
		return content
	}
	status, err := cleanupReportGit(ctx, path, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored")
	if err != nil {
		return content
	}
	content.State = "local"
	content.Files, content.Truncated = cleanupStatusFiles(status)
	return content
}

func cleanupStatusFiles(status string) ([]model.CleanupFile, bool) {
	var files []model.CleanupFile
	records := strings.Split(strings.TrimSuffix(status, "\x00"), "\x00")
	for index := 0; index < len(records) && len(records[index]) >= 4; index++ {
		if len(files) == cleanupReportLimit {
			return files, true
		}
		record := records[index]
		file := model.CleanupFile{Path: record[3:], Status: record[:2], Kind: "tracked"}
		switch file.Status {
		case "??":
			file.Kind = "untracked"
		case "!!":
			file.Kind = "ignored"
		default:
			if strings.ContainsAny(file.Status, "RC") && index+1 < len(records) {
				index++
				file.PreviousPath = records[index]
			}
		}
		files = append(files, file)
	}
	return files, false
}
