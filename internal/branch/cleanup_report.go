package branch

import (
	"context"
	"fmt"
	"regexp"

	"github.com/raithlin/gha/internal/interfaces"
	"github.com/raithlin/gha/pkg/model"
)

type cleanupHistoryReader interface {
	CleanupHistory(context.Context, string, string, string) *model.CleanupHistory
}

var cleanupCommitID = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

func explainCleanupPR(ctx context.Context, history cleanupHistoryReader, provider cleanupEvidenceProvider, base string, entry *model.BranchCleanupCandidate, related *cleanupRelatedPRs) {
	evidence := entry.MergeEvidence
	if evidence.Reason == "no_associated_pr" {
		related.find(ctx, provider, base, entry)
		return
	}
	pr := evidence.PullRequest
	if evidence.Reason != "pr_head_mismatch" || entry.Local == nil || pr == nil || !cleanupCommitID.MatchString(pr.Head.SHA) {
		return
	}
	if entry.CleanupExplanation == nil {
		entry.CleanupExplanation = &model.CleanupExplanation{}
	}
	entry.PRHistory = history.CleanupHistory(ctx, entry.Local.SHA, pr.Head.SHA, fmt.Sprintf("PR #%d head", pr.Number))
	switch entry.PRHistory.State {
	case "contained":
		evidence.Message = "local tip is older and contained in the merged PR head; exact-head cleanup still retains it"
	case "commits_outside_comparison":
		evidence.Message = "local history contains commits absent from the merged PR head; inspect the listed commits before cleanup"
	case "unavailable":
		evidence.Message = "local tip differs from the merged PR head; Git could not verify their local history"
	}
}

func explainUnmergedPR(evidence *model.CleanupMergeEvidence, pr *model.PullRequest) {
	switch {
	case pr.State == "open":
		evidence.PRObservation = "open"
		setCleanupReason(evidence, "pr_not_merged", "associated PR is open; retain its branch")
	case pr.State == "closed" && pr.MergedAt == "":
		evidence.PRObservation = "closed_unmerged"
		setCleanupReason(evidence, "pr_not_merged", "associated PR closed without a merge; retain its branch")
	default:
		evidence.PRObservation = "merge_unavailable"
		setCleanupReason(evidence, "pr_not_merged", "associated PR has unavailable merge evidence; retain its branch")
	}
}

type cleanupRelatedPRs struct {
	state   string
	prs     []*model.PullRequest
	details map[int]*model.PullRequest
}

// find checks a bounded recent page for alternate names. Even an exact SHA
// match is advisory and never changes the original cleanup decision.
func (r *cleanupRelatedPRs) find(ctx context.Context, provider cleanupEvidenceProvider, base string, entry *model.BranchCleanupCandidate) {
	evidence := entry.MergeEvidence
	repo := evidence.Repository
	if entry.Local == nil {
		return
	}
	r.load(ctx, provider, repo, base)
	evidence.RelatedPRSearch = r.state
	for _, listed := range r.prs {
		if listed == nil || listed.Number < 1 || listed.Head.SHA != entry.Local.SHA || listed.Head.Ref == entry.Name {
			continue
		}
		pr := r.detail(ctx, provider, repo, listed.Number)
		if pr == nil || pr.Number != listed.Number {
			evidence.RelatedPRSearch = "unavailable"
			continue
		}
		if alternateCleanupHead(pr, repo, base, entry.Name, entry.Local.SHA) {
			evidence.RelatedPRs = append(evidence.RelatedPRs, cleanupPRReference(pr, "same_tip_other_branch"))
		}
	}
	if len(evidence.RelatedPRs) > 0 {
		evidence.Message = "local tip matches a merged PR under another branch name; the different head name still blocks exact-head cleanup"
	}
}

func cleanupPRReference(pr *model.PullRequest, relation string) model.CleanupPRReference {
	return model.CleanupPRReference{Number: pr.Number, HeadRef: pr.Head.Ref, HeadSHA: pr.Head.SHA, Relation: relation}
}

func cleanupNextStep(entry *model.BranchCleanupCandidate) string {
	switch entry.Reason {
	case "base_branch", "default_branch", "current_branch":
		return "Keep this protected branch. Select a different branch for cleanup."
	case "checked_out_in_worktree":
		return "Inspect the linked worktree. Save any work you need before planning its retirement."
	case model.CleanupTipAtOrAfterCutoff:
		return "Review the cutoff if this branch should be included."
	case model.CleanupTipDateUnavailable:
		return "Inspect the local tip and its committer date, then retry."
	case "provider_unavailable":
		return "Check the repository origin and provider access, then retry inspection."
	case "no_associated_pr":
		return "Verify the branch's merge history before considering cleanup."
	case "pr_not_merged":
		return "Review the associated PR and keep the branch until its work is accounted for."
	case "pr_base_mismatch":
		return "Inspect the reported PR base and choose the intended local base explicitly."
	default:
		return "Review the branch commits and available PR evidence before considering cleanup."
	}
}

func (r *cleanupRelatedPRs) load(ctx context.Context, provider cleanupEvidenceProvider, repo model.RepositoryRef, base string) {
	if r.state != "" {
		return
	}
	const pageSize = 20
	prs, err := provider.ListPullRequests(ctx, repo.Owner, repo.Name, interfaces.ListPRsOptions{State: "closed", Base: base, PerPage: pageSize, Page: 1, Sort: "updated", Direction: "desc"})
	r.state = "unavailable"
	if err == nil {
		r.state, r.prs = "recent_closed_prs", prs[:min(len(prs), pageSize)]
		r.details = make(map[int]*model.PullRequest)
	}
}

func (r *cleanupRelatedPRs) detail(ctx context.Context, provider cleanupEvidenceProvider, repo model.RepositoryRef, number int) *model.PullRequest {
	pr, inspected := r.details[number]
	if !inspected {
		fresh, err := provider.GetPullRequest(ctx, repo.Owner, repo.Name, number)
		if err == nil {
			pr = fresh
		}
		r.details[number] = pr
	}
	return pr
}

func alternateCleanupHead(pr *model.PullRequest, repo model.RepositoryRef, base, branch, tip string) bool {
	return cleanupMerged(pr) && pr.Head.Ref != "" && pr.Head.Ref != branch &&
		pr.Head.SHA == tip && pr.Base.Ref == base &&
		cleanupRepositoryMatches(repo, pr.Head.Repo) && cleanupRepositoryMatches(repo, pr.Base.Repo)
}

func cleanupHistoricalHeads(prs []*model.PullRequest, local *model.Branch) []model.CleanupPRReference {
	var result []model.CleanupPRReference
	for _, pr := range prs {
		if pr == nil || pr.Number < 1 {
			continue
		}
		relation := "historical_head"
		if local != nil && cleanupCommitID.MatchString(pr.Head.SHA) && pr.Head.SHA == local.SHA {
			relation = "same_tip_historical_head"
		}
		result = append(result, cleanupPRReference(pr, relation))
	}
	return result
}
