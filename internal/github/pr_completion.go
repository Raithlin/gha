package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/raithlin/gha/pkg/model"
)

const completionQuery = `query($owner: String!, $repo: String!, $number: Int!, $base: String!) {
  repository(owner: $owner, name: $repo) {
    viewerPermission mergeCommitAllowed squashMergeAllowed rebaseMergeAllowed deleteBranchOnMerge
    mergeQueue(branch: $base) { id }
    pullRequest(number: $number) {
      number state isDraft headRefOid baseRefName mergeable mergeStateStatus reviewDecision
      autoMergeRequest { enabledAt }
      baseRef { refUpdateRule { requiresConversationResolution requiresLinearHistory viewerCanPush } }
    }
  }
}`

type completionRefRule struct {
	Threads *bool `json:"requiresConversationResolution"`
	Linear  *bool `json:"requiresLinearHistory"`
	CanPush *bool `json:"viewerCanPush"`
}

type completionSnapshot struct {
	Permission string          `json:"viewerPermission"`
	Merge      *bool           `json:"mergeCommitAllowed"`
	Squash     *bool           `json:"squashMergeAllowed"`
	Rebase     *bool           `json:"rebaseMergeAllowed"`
	Delete     *bool           `json:"deleteBranchOnMerge"`
	Queue      json.RawMessage `json:"mergeQueue"`
	PR         *struct {
		Number    int             `json:"number"`
		State     string          `json:"state"`
		Draft     *bool           `json:"isDraft"`
		Head      string          `json:"headRefOid"`
		Base      string          `json:"baseRefName"`
		Mergeable string          `json:"mergeable"`
		Policy    string          `json:"mergeStateStatus"`
		Review    json.RawMessage `json:"reviewDecision"`
		AutoMerge json.RawMessage `json:"autoMergeRequest"`
		BaseRef   *struct {
			Rule json.RawMessage `json:"refUpdateRule"`
		} `json:"baseRef"`
	} `json:"pullRequest"`
}

// PRCompletionReadiness reads GitHub policy decisions for the exact PR head.
func (c *GitHubClient) PRCompletionReadiness(ctx context.Context, target model.PRCompletionTarget, base string) []model.PRCompletionEvidence {
	request := map[string]any{"query": completionQuery, "variables": map[string]any{
		"owner": target.Repository.Owner, "repo": target.Repository.Name, "number": target.Number, "base": base,
	}}
	var response struct {
		Data   struct{ Repository *completionSnapshot }
		Errors []struct{ Message string }
	}
	err := c.requestFreshJSON(ctx, http.MethodPost, "graphql", request, &response)
	if err != nil {
		return []model.PRCompletionEvidence{completionEvidence("github_readiness", "unavailable", err.Error())}
	}
	if len(response.Errors) > 0 {
		return []model.PRCompletionEvidence{completionEvidence("github_readiness", "unavailable", response.Errors[0].Message)}
	}
	snapshot := response.Data.Repository
	if snapshot == nil || snapshot.PR == nil {
		return []model.PRCompletionEvidence{completionEvidence("github_readiness", "unavailable", "GitHub did not return the selected repository and PR")}
	}
	pr := snapshot.PR
	if pr.Number != target.Number || pr.Base != base || !strings.EqualFold(pr.Head, target.HeadSHA) || pr.State != "OPEN" {
		return []model.PRCompletionEvidence{completionEvidence("github_readiness", "blocked", "PR identity, state, base or head changed during preflight")}
	}
	evidence := snapshot.evidence(target.Method)
	legacy, legacyThreads := snapshot.refUpdateEvidence(target.Method)
	rules, ruleThreads := c.completionRules(ctx, target, base)
	evidence = append(evidence, legacy, rules)
	if legacyThreads || ruleThreads {
		return append(evidence, c.completionThreads(ctx, target))
	}
	return evidence
}

func (s *completionSnapshot) evidence(method string) []model.PRCompletionEvidence {
	methodAllowed := map[string]*bool{"merge": s.Merge, "squash": s.Squash, "rebase": s.Rebase}[method]
	return []model.PRCompletionEvidence{
		completionBool("draft", s.PR.Draft, false, "PR is a draft", "PR is ready for review"),
		completionStatus("mergeability", s.PR.Mergeable, "MERGEABLE"),
		completionStatus("required_checks_reviews_and_threads", s.PR.Policy, "CLEAN"),
		completionReview(s.PR.Review),
		completionStatus("merge_permission", s.Permission, "WRITE", "MAINTAIN", "ADMIN"),
		completionBool("repository_merge_method", methodAllowed, true, method+" is disabled", method+" is enabled"),
		completionNull("merge_queue", s.Queue, "base branch has a merge queue", "no merge queue reported for the base branch"),
		completionNull("auto_merge", s.PR.AutoMerge, "PR has an active auto-merge request", "no active auto-merge request"),
		completionBranchDeletion(s.Delete),
	}
}

func (s *completionSnapshot) refUpdateEvidence(method string) (model.PRCompletionEvidence, bool) {
	const input = "base_branch_protection"
	var rule *completionRefRule
	if s.PR.BaseRef == nil || json.Unmarshal(s.PR.BaseRef.Rule, &rule) != nil {
		return completionEvidence(input, "unavailable", "GitHub omitted base branch protection"), false
	}
	switch {
	case rule == nil:
		return completionEvidence(input, "ready", "GitHub reports no applicable legacy ref update rule"), false
	case rule.Threads == nil || rule.Linear == nil || rule.CanPush == nil:
		return completionEvidence(input, "unavailable", "GitHub omitted required protection fields"), false
	case !*rule.CanPush:
		return completionEvidence(input, "blocked", "viewer cannot update the protected base branch"), *rule.Threads
	case *rule.Linear && method == "merge":
		return completionEvidence(input, "blocked", "base branch requires linear history"), *rule.Threads
	default:
		return completionEvidence(input, "ready", "legacy ref update rule allows the viewer and merge method"), *rule.Threads
	}
}

func completionEvidence(input, state, detail string) model.PRCompletionEvidence {
	freshness := "fresh"
	if state == "unavailable" {
		freshness = "unavailable"
	}
	return model.PRCompletionEvidence{Input: input, State: state, Freshness: freshness, Detail: detail}
}

func completionStatus(input, value string, allowed ...string) model.PRCompletionEvidence {
	switch {
	case value == "" || value == "UNKNOWN":
		return completionEvidence(input, "unavailable", "GitHub could not determine "+input)
	case slices.Contains(allowed, value):
		return completionEvidence(input, "ready", value)
	default:
		return completionEvidence(input, "blocked", value)
	}
}

func completionBool(input string, value *bool, expected bool, blocked, ready string) model.PRCompletionEvidence {
	switch {
	case value == nil:
		return completionEvidence(input, "unavailable", "GitHub omitted "+input)
	case *value == expected:
		return completionEvidence(input, "ready", ready)
	default:
		return completionEvidence(input, "blocked", blocked)
	}
}

func completionNull(input string, value json.RawMessage, blocked, ready string) model.PRCompletionEvidence {
	switch string(value) {
	case "":
		return completionEvidence(input, "unavailable", "GitHub omitted "+input)
	case "null":
		return completionEvidence(input, "ready", ready)
	default:
		return completionEvidence(input, "blocked", blocked)
	}
}

func completionReview(value json.RawMessage) model.PRCompletionEvidence {
	switch string(value) {
	case "null":
		return completionEvidence("review_decision", "ready", "GitHub reports no separate review decision; the aggregate policy still applies")
	case `"APPROVED"`, `"CHANGES_REQUESTED"`, `"REVIEW_REQUIRED"`:
		return completionStatus("review_decision", strings.Trim(string(value), `"`), "APPROVED")
	default:
		return completionEvidence("review_decision", "unavailable", "GitHub did not return a recognized review decision")
	}
}

func completionBranchDeletion(value *bool) model.PRCompletionEvidence {
	if value == nil {
		return completionEvidence("provider_head_deletion", "unavailable", "GitHub omitted the automatic branch deletion setting")
	}
	if *value {
		return completionEvidence("provider_head_deletion", "ready", "GitHub is configured to automatically delete eligible head branches after merge")
	}
	return completionEvidence("provider_head_deletion", "ready", "GitHub automatic head branch deletion is disabled")
}

type completionRule struct {
	Type       string `json:"type"`
	Parameters struct {
		Methods []string `json:"allowed_merge_methods"`
		Threads *bool    `json:"required_review_thread_resolution"`
	} `json:"parameters"`
}

func (c *GitHubClient) completionRules(ctx context.Context, target model.PRCompletionTarget, base string) (model.PRCompletionEvidence, bool) {
	const pageSize = 100
	const input = "base_branch_rules"
	path := fmt.Sprintf("repos/%s/rules/branches/%s?per_page=%d", target.Repository, url.PathEscape(base), pageSize)
	var rules []completionRule
	if err := c.requestFreshJSON(ctx, http.MethodGet, path, nil, &rules); err != nil {
		return completionEvidence(input, "unavailable", err.Error()), false
	}
	if rules == nil || len(rules) >= pageSize {
		return completionEvidence(input, "unavailable", "GitHub returned absent or potentially truncated effective rules"), false
	}
	threads := false
	for _, rule := range rules {
		evidence := rule.evidence(target.Method)
		if evidence.State != "ready" {
			return evidence, threads
		}
		if rule.Type == "pull_request" && *rule.Parameters.Threads {
			threads = true
		}
	}
	return completionEvidence(input, "ready", "effective rules permit the selected immediate method; GitHub enforces current rules on submission"), threads
}

func (rule completionRule) evidence(method string) model.PRCompletionEvidence {
	const input = "base_branch_rules"
	switch {
	case rule.Type == "merge_queue":
		return completionEvidence(input, "blocked", "base branch requires a merge queue")
	case rule.Type == "update":
		return completionEvidence(input, "blocked", "base branch limits updates to actors with bypass permission")
	case rule.Type == "required_linear_history" && method == "merge":
		return completionEvidence(input, "blocked", "base branch requires linear history")
	case rule.Type == "pull_request" && !slices.Contains(rule.Parameters.Methods, method) && len(rule.Parameters.Methods) > 0:
		return completionEvidence(input, "blocked", "an applicable PR rule disallows "+method)
	case rule.Type == "pull_request" && (len(rule.Parameters.Methods) == 0 || rule.Parameters.Threads == nil):
		return completionEvidence(input, "unavailable", "GitHub omitted merge methods or conversation policy for an applicable PR rule")
	case rule.Type == "":
		return completionEvidence(input, "unavailable", "GitHub returned an unidentified branch rule")
	default:
		return completionEvidence(input, "ready", rule.Type)
	}
}

func (c *GitHubClient) completionThreads(ctx context.Context, target model.PRCompletionTarget) model.PRCompletionEvidence {
	const input = "required_conversations"
	threads, err := c.ListReviewThreads(ctx, target.Repository.Owner, target.Repository.Name, target.Number)
	if err != nil {
		return completionEvidence(input, "unavailable", err.Error())
	}
	for _, thread := range threads {
		if !thread.IsResolved {
			return completionEvidence(input, "blocked", "required review conversations are unresolved")
		}
	}
	return completionEvidence(input, "ready", "all required review conversations are resolved")
}

// MergePR submits an immediate merge, conditioned on the exact reviewed SHA.
func (c *GitHubClient) MergePR(ctx context.Context, target model.PRCompletionTarget) (string, error) {
	body := map[string]string{"sha": target.HeadSHA, "merge_method": target.Method}
	path := fmt.Sprintf("repos/%s/pulls/%d/merge", target.Repository, target.Number)
	var result struct {
		Merged  bool
		SHA     string
		Message string
	}
	client := *c.HTTPClient
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return fmt.Errorf("GitHub redirected the selected merge endpoint")
	}
	mergeClient := *c
	mergeClient.HTTPClient = &client
	if err := mergeClient.requestFreshJSON(ctx, http.MethodPut, path, body, &result); err != nil {
		return "", err
	}
	if !result.Merged {
		return "", fmt.Errorf("GitHub did not confirm merge: %s", result.Message)
	}
	return result.SHA, nil
}

func (c *GitHubClient) requestFreshJSON(ctx context.Context, method, path string, body, result any) error {
	req, err := c.newRequest(ctx, method, path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	return c.decodeResponse(resp, result)
}
