package github

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/raithlin/gha/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const readyCompletionSnapshot = `{"data":{"repository":{"viewerPermission":"WRITE","mergeCommitAllowed":true,"deleteBranchOnMerge":false,"mergeQueue":null,"pullRequest":{"state":"OPEN","number":12,"isDraft":false,"headRefOid":"abc","baseRefName":"release/current","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","reviewDecision":null,"autoMergeRequest":null,"baseRef":{"refUpdateRule":null}}}}}`

func completionTestTarget() model.PRCompletionTarget {
	return model.PRCompletionTarget{Repository: model.RepositoryRef{Owner: "acme", Name: "project"}, Number: 12, HeadSHA: "abc", Method: "merge"}
}

func TestCompletionReadinessRequiresFreshGitHubPolicy(t *testing.T) {
	cases := []struct {
		name, from, to, input, state string
	}{
		{"ordinary", "", "", "review_decision", "ready"},
		{"transport error", readyCompletionSnapshot, "", "github_readiness", "unavailable"},
		{"graphql errors", readyCompletionSnapshot, `{"errors":[{"message":"denied"}]}`, "github_readiness", "unavailable"},
		{"missing target", readyCompletionSnapshot, `{"data":{"repository":null}}`, "github_readiness", "unavailable"},
		{"changed head", `"abc"`, `"new"`, "github_readiness", "blocked"},
		{"draft", `"isDraft":false`, `"isDraft":true`, "draft", "blocked"},
		{"missing draft", `"isDraft":false`, `"isDraft":null`, "draft", "unavailable"},
		{"blocked checks", `"CLEAN"`, `"UNSTABLE"`, "required_checks_reviews_and_threads", "blocked"},
		{"unknown checks", `"CLEAN"`, `"UNKNOWN"`, "required_checks_reviews_and_threads", "unavailable"},
		{"review required", `"reviewDecision":null`, `"reviewDecision":"REVIEW_REQUIRED"`, "review_decision", "blocked"},
		{"unknown review", `"reviewDecision":null`, `"reviewDecision":"UNKNOWN"`, "review_decision", "unavailable"},
		{"read-only viewer", `"WRITE"`, `"READ"`, "merge_permission", "blocked"},
		{"unknown permission", `"WRITE"`, `null`, "merge_permission", "unavailable"},
		{"merge disabled", `"mergeCommitAllowed":true`, `"mergeCommitAllowed":false`, "repository_merge_method", "blocked"},
		{"queue configured", `"mergeQueue":null`, `"mergeQueue":{"id":"queue"}`, "merge_queue", "blocked"},
		{"queue omitted", `"mergeQueue":null,`, "", "merge_queue", "unavailable"},
		{"auto merge active", `"autoMergeRequest":null`, `"autoMergeRequest":{"enabledAt":"now"}`, "auto_merge", "blocked"},
		{"deletion enabled", `"deleteBranchOnMerge":false`, `"deleteBranchOnMerge":true`, "provider_head_deletion", "ready"},
		{"deletion omitted", `"deleteBranchOnMerge":false,`, "", "provider_head_deletion", "unavailable"},
		{"branch missing", `{"refUpdateRule":null}`, `null`, "base_branch_protection", "unavailable"},
		{"branch protection omitted", `"refUpdateRule":null`, `"refUpdateRule":{}`, "base_branch_protection", "unavailable"},
		{"branch permission denied", `"refUpdateRule":null`, `"refUpdateRule":{"requiresConversationResolution":false,"requiresLinearHistory":false,"viewerCanPush":false}`, "base_branch_protection", "blocked"},
		{"legacy linear history", `"refUpdateRule":null`, `"refUpdateRule":{"requiresConversationResolution":false,"requiresLinearHistory":true,"viewerCanPush":true}`, "base_branch_protection", "blocked"},
		{"legacy required threads", `"refUpdateRule":null`, `"refUpdateRule":{"requiresConversationResolution":true,"requiresLinearHistory":false,"viewerCanPush":true}`, "required_conversations", "ready"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := strings.Replace(readyCompletionSnapshot, tc.from, tc.to, 1)
			client, closeServer := newTestClient(t, completionEvidenceHandler(t, snapshot, "[]", "true"))
			defer closeServer()
			signals := client.PRCompletionReadiness(context.Background(), completionTestTarget(), "release/current")
			assertCompletionEvidence(t, signals, tc.input, tc.state)
		})
	}
}

func TestCompletionReadinessAppliesEffectiveRules(t *testing.T) {
	cases := []struct{ name, rules, threads, input, state string }{
		{"unavailable rules", "", "", "base_branch_rules", "unavailable"},
		{"null rules", "null", "", "base_branch_rules", "unavailable"},
		{"potential truncation", "[" + strings.Repeat(`{"type":"deletion"},`, 99) + `{"type":"update"}]`, "", "base_branch_rules", "unavailable"},
		{"queue", `[{"type":"merge_queue"}]`, "", "base_branch_rules", "blocked"},
		{"bypass only", `[{"type":"update"}]`, "", "base_branch_rules", "blocked"},
		{"linear", `[{"type":"required_linear_history"}]`, "", "base_branch_rules", "blocked"},
		{"method mismatch", `[{"type":"pull_request","parameters":{"allowed_merge_methods":["squash"]}}]`, "", "base_branch_rules", "blocked"},
		{"method omitted", `[{"type":"pull_request"}]`, "", "base_branch_rules", "unavailable"},
		{"unknown rule", `[{}]`, "", "base_branch_rules", "unavailable"},
		{"optional conversations", `[{"type":"pull_request","parameters":{"allowed_merge_methods":["merge"],"required_review_thread_resolution":false}}]`, "", "base_branch_rules", "ready"},
		{"unresolved conversations", `[{"type":"pull_request","parameters":{"allowed_merge_methods":["merge"],"required_review_thread_resolution":true}}]`, "false", "required_conversations", "blocked"},
		{"missing conversations", `[{"type":"pull_request","parameters":{"allowed_merge_methods":["merge"],"required_review_thread_resolution":true}}]`, "null", "required_conversations", "unavailable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, closeServer := newTestClient(t, completionEvidenceHandler(t, readyCompletionSnapshot, tc.rules, tc.threads))
			defer closeServer()
			signals := client.PRCompletionReadiness(context.Background(), completionTestTarget(), "release/current")
			assertCompletionEvidence(t, signals, tc.input, tc.state)
		})
	}
}

func completionEvidenceHandler(t *testing.T, snapshot, rules, threads string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "no-cache", r.Header.Get("Cache-Control"))
		if r.Method == http.MethodGet {
			assert.Equal(t, "/repos/acme/project/rules/branches/release%2Fcurrent", r.URL.EscapedPath())
			assert.Equal(t, "100", r.URL.Query().Get("per_page"))
			_, _ = io.WriteString(w, rules)
			return
		}
		assert.Equal(t, "/graphql", r.URL.Path)
		var query struct{ Query string }
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&query))
		if strings.Contains(query.Query, "reviewThreads") {
			_, _ = io.WriteString(w, `{"data":{"repository":{"pullRequest":{"reviewThreads":{"nodes":[{"isResolved":`+threads+`}],"pageInfo":{"hasNextPage":false}}}}}}`)
			return
		}
		_, _ = io.WriteString(w, snapshot)
	}
}

func assertCompletionEvidence(t *testing.T, evidence []model.PRCompletionEvidence, input, state string) {
	t.Helper()
	for _, signal := range evidence {
		if signal.Input == input {
			assert.Equal(t, state, signal.State)
			assert.NotEmpty(t, signal.Detail)
			return
		}
	}
	t.Fatalf("signal %q missing from %+v", input, evidence)
}

func TestMergePRUsesSHAConditionAndRefusesRedirects(t *testing.T) {
	for _, tc := range []struct {
		body            string
		redirect, fails bool
	}{
		{body: `{"merged":true,"sha":"merged-commit"}`},
		{body: `{"merged":false,"message":"protected"}`, fails: true},
		{redirect: true, fails: true},
	} {
		client, closeServer := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPut, r.Method)
			assert.Equal(t, "/repos/acme/project/pulls/12/merge", r.URL.Path)
			var body map[string]string
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.Equal(t, map[string]string{"sha": "abc", "merge_method": "merge"}, body)
			if tc.redirect {
				http.Redirect(w, r, "/unexpected-target", http.StatusTemporaryRedirect)
				return
			}
			_, _ = io.WriteString(w, tc.body)
		}))
		commit, err := client.MergePR(context.Background(), completionTestTarget())
		closeServer()
		if tc.fails {
			require.Error(t, err)
			assert.Empty(t, commit)
		} else {
			require.NoError(t, err)
			assert.Equal(t, "merged-commit", commit)
		}
	}
}
