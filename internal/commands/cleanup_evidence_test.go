package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raithlin/gha/internal/branch"
	"github.com/raithlin/gha/internal/git"
	"github.com/raithlin/gha/internal/github"
	"github.com/raithlin/gha/internal/interfaces"
	"github.com/raithlin/gha/pkg/model"
	"github.com/stretchr/testify/require"
)

func TestMergedPRCleanupCommandAcrossMergeStrategies(t *testing.T) {
	for _, strategy := range []string{"merge", "squash", "rebase"} {
		t.Run(strategy, func(t *testing.T) {
			root := commandWorktreeRepository(t)
			runCommandGit(t, root, "remote", "add", "origin", "https://github.com/acme/project.git")
			runCommandGit(t, root, "checkout", "-b", "topic")
			require.NoError(t, os.WriteFile(filepath.Join(root, "feature.txt"), []byte("landed work\n"), 0600))
			runCommandGit(t, root, "add", "feature.txt")
			runCommandGit(t, root, "commit", "-m", "feature")
			sha := strings.TrimSpace(runCommandGit(t, root, "rev-parse", "HEAD"))
			runCommandGit(t, root, "checkout", "main")
			runCommandGit(t, root, "commit", "--allow-empty", "-m", "base advances")
			switch strategy {
			case "merge":
				runCommandGit(t, root, "merge", "--no-ff", "topic", "-m", "merge PR")
			case "squash":
				runCommandGit(t, root, "merge", "--squash", "topic")
				runCommandGit(t, root, "commit", "-m", "squash PR")
			case "rebase":
				runCommandGit(t, root, "cherry-pick", sha)
			}
			before := runCommandGit(t, root, "show-ref")
			repo := &model.Repository{Name: "project", Owner: model.User{Login: "acme"}, DefaultBranch: "main"}
			pr := &model.PullRequest{Number: 7, State: "closed", MergedAt: "2026-01-01T12:00:00Z", Head: model.BranchRef{Ref: "topic", SHA: sha, Repo: repo}, Base: model.BranchRef{Ref: "main", Repo: repo}}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, http.MethodGet, r.Method)
				var value any
				switch r.URL.Path {
				case "/repos/acme/project":
					value = repo
				case "/repos/acme/project/pulls":
					if r.URL.Query().Get("head") == "" {
						require.Equal(t, "20", r.URL.Query().Get("per_page"))
						require.Equal(t, "closed", r.URL.Query().Get("state"))
						value = []*model.PullRequest{pr}
						break
					}
					require.Equal(t, "2", r.URL.Query().Get("per_page"))
					require.Equal(t, "all", r.URL.Query().Get("state"))
					value = []*model.PullRequest{}
					if r.URL.Query().Get("head") == "acme:topic" {
						value = []*model.PullRequest{pr}
					}
				case "/repos/acme/project/pulls/7":
					value = pr
				default:
					t.Errorf("unexpected request %s", r.URL)
					http.Error(w, "unexpected", 500)
					return
				}
				require.NoError(t, json.NewEncoder(w).Encode(value))
			}))
			defer server.Close()
			baseURL, err := url.Parse(server.URL + "/")
			require.NoError(t, err)
			provider := &github.GitHubClient{HTTPClient: server.Client(), BaseURL: baseURL}
			for _, format := range []string{"json", "text"} {
				cmd := newBranchesCmd(branch.NewService(git.NewBranchLister(root), provider))
				var out, diagnostics bytes.Buffer
				cmd.SetOut(&out)
				cmd.SetErr(&diagnostics)
				cmd.SetArgs([]string{"cleanup", "--path", root, "--base", "main", "--merged-prs", "--format", format})
				require.NoError(t, cmd.Execute())
				require.Empty(t, diagnostics.String())
				if format == "json" {
					var result model.BranchCleanup
					require.NoError(t, json.Unmarshal(out.Bytes(), &result))
					require.Len(t, result.Candidates, 1)
					require.Equal(t, "topic", result.Candidates[0].Name)
					require.Equal(t, "fresh", result.Candidates[0].MergeEvidence.State)
				} else {
					require.Contains(t, out.String(), "merged pr head matches")
					require.Contains(t, out.String(), "#7")
					require.Contains(t, out.String(), "fresh")
				}
			}
			require.Equal(t, before, runCommandGit(t, root, "show-ref"))
		})
	}
}

func TestMergedPRCleanupWithoutOriginReportsUnavailable(t *testing.T) {
	root := commandWorktreeRepository(t)
	runCommandGit(t, root, "branch", "topic")
	cmd := newBranchesCleanupCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--path", root, "--base", "main", "--merged-prs", "--format", "json"})
	require.NoError(t, cmd.Execute())
	var result model.BranchCleanup
	require.NoError(t, json.Unmarshal(out.Bytes(), &result))
	require.Empty(t, result.Candidates)
	require.Equal(t, "provider_unavailable", result.Excluded[1].Reason)
	require.Equal(t, "unavailable", result.Excluded[1].MergeEvidence.State)
}

func TestCleanupReportsRetainedWorktreeContents(t *testing.T) {
	root := commandWorktreeRepository(t)
	runCommandGit(t, root, "branch", "topic")
	linked := filepath.Join(t.TempDir(), "linked")
	runCommandGit(t, root, "worktree", "add", linked, "topic")
	require.NoError(t, os.WriteFile(filepath.Join(linked, ".gitignore"), []byte("build.bin\n"), 0600))
	runCommandGit(t, linked, "add", ".gitignore")
	runCommandGit(t, linked, "commit", "-m", "Ignore build output")
	require.NoError(t, os.WriteFile(filepath.Join(linked, ".gitignore"), []byte("build.bin\ncache/\n"), 0600))
	for _, name := range []string{"build.bin", "notes.txt"} {
		require.NoError(t, os.WriteFile(filepath.Join(linked, name), []byte("local data\n"), 0600))
	}
	before := runCommandGit(t, root, "show-ref")
	for _, format := range []string{"json", "text"} {
		cmd := newBranchesCleanupCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"--path", root, "--base", "main", "--format", format})
		require.NoError(t, cmd.Execute())
		for _, value := range []string{"tracked", "untracked", "ignored", ".gitignore", "build.bin", "notes.txt"} {
			require.Contains(t, out.String(), value)
		}
		if format == "json" {
			require.Contains(t, out.String(), "\"next_step\"")
			require.Contains(t, out.String(), "\"local_history\"")
		}
	}
	require.Equal(t, before, runCommandGit(t, root, "show-ref"))
}

func TestCleanupReportsPRHistoryWithoutChangingEligibility(t *testing.T) {
	root, provider := cleanupApplyFixture(t)
	head := provider.pr.Head.SHA
	runCommandGit(t, root, "branch", "alternate", head)
	runCommandGit(t, root, "branch", "newer", head)
	runCommandGit(t, root, "checkout", "newer")
	runCommandGit(t, root, "commit", "--allow-empty", "-m", "Local only")
	newer := strings.TrimSpace(runCommandGit(t, root, "rev-parse", "HEAD"))
	runCommandGit(t, root, "checkout", "main")
	runCommandGit(t, root, "branch", "-f", "topic", "main")
	runCommandGit(t, root, "branch", "reused", head)
	runCommandGit(t, root, "branch", "open", head)
	runCommandGit(t, root, "branch", "unknown", head)
	prs := map[int]*model.PullRequest{7: provider.pr}
	for number, name := range map[int]string{8: "reused", 9: "reused", 10: "newer", 11: "open", 12: "unknown"} {
		pr := *provider.pr
		pr.Number, pr.Head.Ref = number, name
		prs[number] = &pr
	}
	prs[8].Head.SHA = newer
	prs[11].State, prs[11].MergedAt = "open", ""
	prs[12].Head.SHA = strings.Repeat("f", 40)
	p := &cleanupReportTestProvider{cleanupApplyProvider: provider, prs: prs}
	before := runCommandGit(t, root, "show-ref")
	for _, format := range []string{"json", "text"} {
		cmd := newBranchesCmd(branch.NewService(git.NewBranchLister(root), p))
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"cleanup", "--path", root, "--base", "main", "--merged-prs", "--format", format})
		require.NoError(t, cmd.Execute())
		if format == "text" {
			for _, expected := range []string{"older and contained", "same tip other branch", "Related PR #9", "associated PR is open", "could not verify", newer} {
				require.Contains(t, out.String(), expected)
			}
			continue
		}
		var result model.BranchCleanup
		require.NoError(t, json.Unmarshal(out.Bytes(), &result))
		require.Empty(t, result.Candidates)
		entries := map[string]*model.BranchCleanupCandidate{}
		for _, entry := range result.Excluded {
			entries[entry.Name] = entry
		}
		require.Equal(t, "contained", entries["topic"].PRHistory.State)
		require.Equal(t, "pr_head_mismatch", entries["topic"].Reason)
		require.Equal(t, "no_associated_pr", entries["alternate"].Reason)
		require.Equal(t, "same_tip_other_branch", entries["alternate"].MergeEvidence.RelatedPRs[0].Relation)
		require.Equal(t, "ambiguous_pr_history", entries["reused"].Reason)
		require.Len(t, entries["reused"].MergeEvidence.RelatedPRs, 2)
		require.Equal(t, "same_tip_historical_head", entries["reused"].MergeEvidence.RelatedPRs[1].Relation)
		require.Equal(t, []string{newer}, entries["newer"].PRHistory.Commits)
		require.Equal(t, "open", entries["open"].MergeEvidence.PRObservation)
		require.Equal(t, "unavailable", entries["unknown"].PRHistory.State)
	}
	require.Equal(t, before, runCommandGit(t, root, "show-ref"))
}

type cleanupReportTestProvider struct {
	*cleanupApplyProvider
	prs map[int]*model.PullRequest
}

func (p *cleanupReportTestProvider) ListPullRequests(_ context.Context, owner, _ string, options interfaces.ListPRsOptions) ([]*model.PullRequest, error) {
	var matching []*model.PullRequest
	for number := 7; number <= 12; number++ {
		pr := p.prs[number]
		if options.Head == owner+":"+pr.Head.Ref || options.Head == "" && pr.Number == 7 {
			matching = append(matching, pr)
		}
	}
	return matching, nil
}

func (p *cleanupReportTestProvider) GetPullRequest(_ context.Context, _, _ string, number int) (*model.PullRequest, error) {
	return p.prs[number], nil
}

func TestCleanupForcePreviewReportsAtRiskCommitsAndFiles(t *testing.T) {
	root, provider := cleanupApplyFixture(t)
	linked := filepath.Join(t.TempDir(), "linked")
	runCommandGit(t, root, "worktree", "add", linked, "topic")
	runCommandGit(t, linked, "commit", "--allow-empty", "-m", "Local only")
	local := strings.TrimSpace(runCommandGit(t, linked, "rev-parse", "HEAD"))
	require.NoError(t, os.WriteFile(filepath.Join(linked, "local notes"), []byte("keep"), 0600))
	plan, diagnostics, err := executeCleanupApply(t, root, provider, "", "--local", "--worktree", linked, "--force", "topic", "--dry-run")
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	entry := bulkResult(t, plan, "topic")
	require.Equal(t, "planned", entry.Worktree)
	require.Equal(t, "planned", entry.Local)
	require.Equal(t, []string{local}, entry.PRHistory.Commits)
	require.Equal(t, linked, entry.WorktreeStatus.Path)
	require.Equal(t, []model.CleanupFile{{Kind: "untracked", Status: "??", Path: "local notes"}}, entry.WorktreeStatus.Files)
	require.FileExists(t, filepath.Join(linked, "local notes"))
	require.Equal(t, local, strings.TrimSpace(runCommandGit(t, root, "rev-parse", "topic")))
	cmd := newBranchesCmd(branch.NewService(git.NewBranchLister(root), provider))
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"cleanup", "apply", "topic", "--path", root, "--base", "main", "--local", "--worktree", linked, "--force", "topic", "--dry-run"})
	require.NoError(t, cmd.Execute())
	for _, expected := range []string{local, linked, "local notes", "untracked", "confirmation required"} {
		require.Contains(t, out.String(), expected)
	}
}
