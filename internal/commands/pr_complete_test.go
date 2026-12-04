package commands

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/raithlin/gha/internal/github"
	"github.com/raithlin/gha/internal/review"
	"github.com/raithlin/gha/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPRComplete(t *testing.T) {
	for _, scenario := range []string{"ordinary", "changed", "unavailable", "partial", "ambiguous", "base_changed", "base_at_submission", "base_after_merge", "unconfirmed", "queue", "method", "required_threads", "missing_threads", "merge_only"} {
		t.Run(scenario, func(t *testing.T) {
			testPRComplete(t, scenario)
		})
	}
}

func testPRComplete(t *testing.T, scenario string) {
	root, fixture := lifecycleCommandFixture(t)
	pr := fixture.pr
	pr.Base = pr.Head
	pr.Base.Ref = "main"
	head := pr.Head.SHA
	path := filepath.Join(t.TempDir(), "work")
	runCommandGit(t, root, "worktree", "add", "-b", "feature", path)
	runCommandGit(t, root, "config", "branch.feature.gha-pr", "acme/project#42")
	index := strings.TrimSpace(runCommandGit(t, path, "rev-parse", "--path-format=absolute", "--git-path", "index"))
	indexTime := time.Unix(1_000_000_000, 0)
	require.NoError(t, os.Chtimes(index, indexTime, indexTime))
	var writes atomic.Int32
	server := completionTestServer(t, pr, head, path, scenario, &writes)
	t.Cleanup(server.Close)
	base, err := url.Parse(server.URL + "/")
	require.NoError(t, err)
	service := review.NewService(&github.GitHubClient{BaseURL: base, HTTPClient: server.Client()})
	run := func(format string, flags ...string) (string, error) {
		var stdout, stderr bytes.Buffer
		cmd := newPRCmd(service, nil)
		cmd.SetOut(&stdout)
		cmd.SetErr(&stderr)
		args := []string{"complete", "42", "--repo", "acme/project", "--base", "main", "--head-sha", head, "--method", "squash", "--format", format}
		if scenario != "merge_only" && scenario != "base_after_merge" {
			args = append(args, "--path", root, "--worktree", path)
		}
		cmd.SetArgs(append(args, flags...))
		err := cmd.Execute()
		return stdout.String(), err
	}
	preview, err := run("text", "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, preview, head)
	assert.Zero(t, writes.Load())
	assert.DirExists(t, path)
	stat, err := os.Stat(index)
	require.NoError(t, err)
	assert.True(t, stat.ModTime().Equal(indexTime), "preview changed the Git index")
	result, err := run("json")
	switch scenario {
	case "changed", "base_changed", "base_at_submission", "unavailable", "queue", "method", "required_threads", "missing_threads":
		require.Error(t, err)
		assert.Contains(t, result, `"merge_state": "blocked"`)
		assert.Zero(t, writes.Load())
		assert.DirExists(t, path)
		return
	case "unconfirmed":
		require.Error(t, err)
		assert.Contains(t, result, `"merge_state": "unconfirmed"`)
		assert.EqualValues(t, 1, writes.Load())
		assert.DirExists(t, path)
		return
	case "base_after_merge":
		require.ErrorContains(t, err, "destination")
		assert.Contains(t, result, `"merge_state": "unconfirmed"`)
		assert.Contains(t, result, `"submission_state": "confirmed"`)
		assert.EqualValues(t, 1, writes.Load())
		return
	case "ambiguous":
		require.ErrorContains(t, err, "submission")
		assert.Contains(t, result, `"merge_state": "observed_merged"`)
		assert.Contains(t, result, `"submission_state": "unconfirmed"`)
		assert.Contains(t, result, `"retirement_state": "completed"`)
		assert.EqualValues(t, 1, writes.Load())
		assert.NoDirExists(t, path)
		return
	case "merge_only":
		require.NoError(t, err)
		assert.Contains(t, result, `"retirement_state": "not_requested"`)
		assert.EqualValues(t, 1, writes.Load())
		assert.DirExists(t, path)
		return
	case "partial":
		require.Error(t, err)
		assert.Contains(t, result, `"merge_state": "merged"`)
		assert.Contains(t, result, `"retirement_state": "kept"`)
		require.NoError(t, os.Remove(filepath.Join(path, "dirty")))
		result, err = run("json", "--cleanup-only")
	}
	require.NoError(t, err)
	assert.Contains(t, result, `"retirement_state": "completed"`)
	assert.EqualValues(t, 1, writes.Load())
	assert.NoDirExists(t, path)
	assert.Equal(t, head, strings.TrimSpace(runCommandGit(t, root, "rev-parse", "refs/heads/feature")))
}

func completionTestServer(t *testing.T, pr *model.PullRequest, head, path, scenario string, writes *atomic.Int32) *httptest.Server {
	t.Helper()
	var lock sync.Mutex
	reads := 0
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		defer lock.Unlock()
		switch r.Method + " " + r.URL.Path {
		case "GET /repos/acme/project/pulls/42":
			reads++
			assert.Equal(t, "no-cache", r.Header.Get("Cache-Control"))
			current := *pr
			if scenario == "changed" && reads > 1 {
				current.Head.SHA = strings.Repeat("a", 40)
			}
			if (scenario == "base_changed" && reads > 1) || (scenario == "base_at_submission" && reads == 3) {
				current.Base.Ref = "other"
			}
			body, err := json.Marshal(current)
			if assert.NoError(t, err) {
				_, _ = w.Write(body)
			}
		case "POST /graphql":
			serveCompletionSnapshot(t, w, r, head, scenario)
		case "GET /repos/acme/project/rules/branches/main":
			rules := "[]"
			switch scenario {
			case "method":
				rules = `[{"type":"pull_request","parameters":{"allowed_merge_methods":["merge"]}}]`
			case "required_threads", "missing_threads":
				rules = `[{"type":"pull_request","parameters":{"allowed_merge_methods":["squash"],"required_review_thread_resolution":true}}]`
			}
			_, _ = io.WriteString(w, rules)
		case "PUT /repos/acme/project/pulls/42/merge":
			writes.Add(1)
			serveCompletionMerge(t, w, r, pr, head, path, scenario)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func serveCompletionMerge(t *testing.T, w http.ResponseWriter, r *http.Request, pr *model.PullRequest, head, path, scenario string) {
	t.Helper()
	var body map[string]string
	assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
	assert.Equal(t, map[string]string{"sha": head, "merge_method": "squash"}, body)
	if scenario == "unconfirmed" {
		w.WriteHeader(http.StatusGatewayTimeout)
		return
	}
	pr.State, pr.MergedAt = "closed", "2026-12-03T00:00:00Z"
	if scenario == "base_after_merge" {
		pr.Base.Ref = "other"
	}
	if scenario == "partial" {
		assert.NoError(t, os.WriteFile(filepath.Join(path, "dirty"), []byte("local"), 0600))
	}
	if scenario == "ambiguous" {
		w.WriteHeader(http.StatusGatewayTimeout)
		return
	}
	_, _ = io.WriteString(w, `{"merged":true,"sha":"`+head+`"}`)
}

func serveCompletionSnapshot(t *testing.T, w http.ResponseWriter, r *http.Request, head, scenario string) {
	t.Helper()
	var query struct {
		Query     string
		Variables map[string]any
	}
	assert.NoError(t, json.NewDecoder(r.Body).Decode(&query))
	assert.Equal(t, float64(42), query.Variables["number"])
	if strings.Contains(query.Query, "reviewThreads") {
		if scenario == "missing_threads" {
			_, _ = io.WriteString(w, `{"data":{"repository":{"pullRequest":{}}}}`)
		} else {
			_, _ = io.WriteString(w, `{"data":{"repository":{"pullRequest":{"reviewThreads":{"nodes":[{"isResolved":false}],"pageInfo":{"hasNextPage":false}}}}}}`)
		}
		return
	}
	assert.Equal(t, "main", query.Variables["base"])
	snapshot := `{"data":{"repository":{"viewerPermission":"WRITE","squashMergeAllowed":true,"deleteBranchOnMerge":false,"mergeQueue":null,"pullRequest":{"state":"OPEN","number":42,"isDraft":false,"headRefOid":"HEAD_SHA","baseRefName":"main","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","reviewDecision":"APPROVED","autoMergeRequest":null,"baseRef":{"refUpdateRule":null}}}}}`
	switch scenario {
	case "unavailable":
		snapshot = strings.ReplaceAll(snapshot, `"CLEAN"`, `"UNKNOWN"`)
	case "queue":
		snapshot = strings.ReplaceAll(snapshot, `"mergeQueue":null`, `"mergeQueue":{"id":"queue"}`)
	}
	_, _ = io.WriteString(w, strings.ReplaceAll(snapshot, "HEAD_SHA", head))
}

func TestPRCompletionRequiresExplicitTargets(t *testing.T) {
	valid := prCompletionOptions{repository: "acme/project", base: "main", head: strings.Repeat("A", 40), method: "squash", dryRun: true}
	target, err := valid.target("42")
	require.NoError(t, err)
	assert.Equal(t, strings.ToLower(valid.head), target.HeadSHA)
	_, err = valid.target("0")
	require.ErrorContains(t, err, "invalid pull request number")

	cases := []struct {
		message string
		change  func(*prCompletionOptions)
	}{
		{"base repository", func(o *prCompletionOptions) { o.repository = "" }},
		{"base repository", func(o *prCompletionOptions) { o.repository = "acme/project?redirect" }},
		{"--base", func(o *prCompletionOptions) { o.base = "" }},
		{"full 40-character", func(o *prCompletionOptions) { o.head = "1234567" }},
		{"select --method", func(o *prCompletionOptions) { o.method = "" }},
		{"both --path and --worktree", func(o *prCompletionOptions) { o.path = "." }},
		{"both --path and --worktree", func(o *prCompletionOptions) { o.worktree = "../linked" }},
		{"both --path and --worktree", func(o *prCompletionOptions) { o.cleanupOnly = true }},
	}
	for _, tc := range cases {
		options := valid
		tc.change(&options)
		_, err := options.target("42")
		assert.ErrorContains(t, err, tc.message)
	}
}

func TestPRCompletionInspectsBeforeAnySubmission(t *testing.T) {
	_, fixture := lifecycleCommandFixture(t)
	fixture.pr.Base = fixture.pr.Head
	fixture.pr.Base.Ref = "main"
	target := model.PRCompletionTarget{
		Repository: model.RepositoryRef{Owner: "acme", Name: "project"},
		Number:     42, Base: "main", HeadSHA: fixture.pr.Head.SHA, Method: "merge",
	}
	cases := []struct {
		name    string
		service *review.Service
		options prCompletionOptions
		detail  string
	}{
		{"no service", nil, prCompletionOptions{dryRun: true}, "service is not configured"},
		{"lookup failed", review.NewService(&lifecycleProvider{getErr: assert.AnError}), prCompletionOptions{dryRun: true}, assert.AnError.Error()},
		{"identity absent", review.NewService(&lifecycleProvider{}), prCompletionOptions{dryRun: true}, "did not establish"},
		{"cleanup before merge", review.NewService(fixture), prCompletionOptions{dryRun: true, cleanupOnly: true}, "requires the reviewed revision to be merged"},
		{"unsupported provider", review.NewService(fixture), prCompletionOptions{dryRun: true}, "does not support completion readiness"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := runPRCompletion(t.Context(), tc.service, target, &tc.options)
			require.NoError(t, err)
			require.NotEmpty(t, result.Evidence)
			assert.Contains(t, result.Evidence[len(result.Evidence)-1].Detail, tc.detail)
			assert.Equal(t, "blocked", result.MergeState)
		})
	}
	fixture.pr.State = "closed"
	options := &prCompletionOptions{}
	result, err := runPRCompletion(t.Context(), review.NewService(fixture), target, options)
	require.Error(t, err)
	assert.Equal(t, "blocked", result.MergeState)
	assert.Contains(t, result.Evidence[len(result.Evidence)-1].Detail, "closed without a confirmed merge")
}
