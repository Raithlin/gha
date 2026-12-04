package commands

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/raithlin/gha/internal/git"
	"github.com/raithlin/gha/internal/output"
	"github.com/raithlin/gha/internal/review"
	"github.com/raithlin/gha/pkg/model"
	"github.com/spf13/cobra"
)

type prCompletionOptions struct {
	repository, base, head, method, path, worktree, format string
	dryRun, cleanupOnly                                    bool
}

var reviewedSHA = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)
var repositoryPart = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)

func newPRCompleteCmd(service *review.Service) *cobra.Command {
	options := &prCompletionOptions{}
	cmd := &cobra.Command{
		Use: "complete <number>", Short: "Preview or apply an immediate merge of the reviewed revision",
		Args: exactArgsWithFormat(1, &options.format), SilenceUsage: true, SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := output.ParseFormat(options.format)
			if err != nil {
				return err
			}
			target, err := options.target(args[0])
			if err != nil {
				return renderCommandError(cmd, format, "invalid_pr_completion", err)
			}
			result, err := runPRCompletion(cmd.Context(), service, target, options)
			if writeErr := output.PRCompletion(cmd.OutOrStdout(), format, result); writeErr != nil {
				err = errors.Join(err, writeErr)
			}
			if err == nil {
				return nil
			}
			return renderCommandError(cmd, format, "pr_completion_failed", err)
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&options.repository, "repo", "r", "", "Explicit base repository (owner/repo)")
	flags.StringVar(&options.base, "base", "", "Expected base branch of the reviewed PR")
	flags.StringVar(&options.head, "head-sha", "", "Full 40-character SHA of the reviewed head")
	flags.StringVar(&options.method, "method", "", "Explicit merge method: merge, squash or rebase")
	flags.StringVar(&options.path, "path", "", "Explicit source checkout for requested retirement")
	flags.StringVar(&options.worktree, "worktree", "", "Explicit linked worktree to retire after merge")
	flags.StringVarP(&options.format, "format", "f", "text", "Output format (text, json, yaml)")
	flags.BoolVar(&options.dryRun, "dry-run", false, "Inspect readiness and effects without writes")
	flags.BoolVar(&options.cleanupOnly, "cleanup-only", false, "Only retire the worktree after confirming this revision merged")
	return cmd
}

func (o *prCompletionOptions) target(numberText string) (model.PRCompletionTarget, error) {
	target := model.PRCompletionTarget{}
	repository, err := git.ParseRepository(o.repository)
	number, numberErr := strconv.Atoi(numberText)
	switch {
	case err != nil || !repositoryPart.MatchString(repository.Owner) || !repositoryPart.MatchString(repository.Name):
		return target, fmt.Errorf("select the explicit base repository with --repo owner/repo")
	case numberErr != nil || number < 1:
		return target, fmt.Errorf("invalid pull request number %q", numberText)
	case strings.TrimSpace(o.base) == "":
		return target, fmt.Errorf("select --base with the expected base branch name")
	case !reviewedSHA.MatchString(o.head):
		return target, fmt.Errorf("--head-sha requires the full 40-character reviewed SHA")
	case o.method != "merge" && o.method != "squash" && o.method != "rebase":
		return target, fmt.Errorf("select --method merge, squash or rebase")
	case (strings.TrimSpace(o.path) == "") != (strings.TrimSpace(o.worktree) == "") || (o.cleanupOnly && strings.TrimSpace(o.worktree) == ""):
		return target, fmt.Errorf("retirement requires both --path and --worktree")
	}
	return model.PRCompletionTarget{Repository: repository, Number: number, Base: o.base, HeadSHA: strings.ToLower(o.head), Method: o.method}, nil
}

func runPRCompletion(ctx context.Context, service *review.Service, target model.PRCompletionTarget, options *prCompletionOptions) (*model.PRCompletion, error) {
	result := &model.PRCompletion{
		SchemaVersion: model.PRCompletionSchemaVersion, Target: target, DryRun: options.dryRun, CleanupOnly: options.cleanupOnly,
		MergeState: "blocked", SubmissionState: "not_attempted", RetirementState: "not_requested", SourceCheckout: options.path, WorktreePath: options.worktree,
		Evidence: []model.PRCompletionEvidence{}, Next: "Inspect the blockers and repeat the preview after resolving them.",
	}
	if options.worktree != "" {
		result.RetirementState = "deferred"
	}
	pr, evidence := completionPR(ctx, service, target)
	result.Evidence = append(result.Evidence, evidence)
	if evidence.State != "ready" {
		return result, blockedCompletion(options)
	}
	if pr.MergedAt != "" {
		result.MergeState = "already_merged"
		return result, finishPRCompletion(ctx, result, pr)
	}
	if options.cleanupOnly || pr.State != "open" {
		state := "PR is closed without a confirmed merge"
		if options.cleanupOnly {
			state = "cleanup-only requires the reviewed revision to be merged"
		}
		result.Evidence = append(result.Evidence, completionInput("merge_lifecycle", "blocked", state))
		return result, blockedCompletion(options)
	}
	if options.worktree != "" {
		// Preview the post-merge state without changing the provider PR or the checkout.
		closed := *pr
		closed.State = "closed"
		assessCompletionRetirement(ctx, result, &closed, true)
	}
	readiness := service.CompletionReadiness(ctx, target, target.Base)
	if len(readiness) == 0 {
		readiness = []model.PRCompletionEvidence{completionInput("github_readiness", "unavailable", "provider does not support completion readiness")}
	}
	result.Evidence = append(result.Evidence, readiness...)
	for _, signal := range readiness {
		if signal.State != "ready" {
			return result, blockedCompletion(options)
		}
	}
	result.MergeState = "planned"
	result.Next = "Review the planned effects, then rerun without --dry-run using the same target and reviewed SHA."
	if options.dryRun {
		return result, nil
	}
	return result, applyPRCompletion(ctx, service, result, pr)
}

func blockedCompletion(options *prCompletionOptions) error {
	if options.dryRun {
		return nil
	}
	return fmt.Errorf("PR completion is blocked; inspect the readiness result")
}

func completionInput(input, state, detail string) model.PRCompletionEvidence {
	freshness := "fresh"
	if state == "unavailable" {
		freshness = "unavailable"
	}
	return model.PRCompletionEvidence{Input: input, State: state, Freshness: freshness, Detail: detail}
}

func completionPR(ctx context.Context, service *review.Service, target model.PRCompletionTarget) (*model.PullRequest, model.PRCompletionEvidence) {
	const input = "pr_identity_and_lifecycle"
	if service == nil {
		return nil, completionInput(input, "unavailable", "PR service is not configured")
	}
	pr, err := service.Get(ctx, target.Repository, target.Number)
	if err != nil {
		return nil, completionInput(input, "unavailable", err.Error())
	}
	if !hasCompletionIdentity(pr, target) {
		return nil, completionInput(input, "unavailable", "provider did not establish the base, head repository/ref/SHA and lifecycle of the selected PR")
	}
	if pr.Base.Ref != target.Base {
		return nil, completionInput(input, "blocked", fmt.Sprintf("expected base %q but GitHub reports %q", target.Base, pr.Base.Ref))
	}
	if !strings.EqualFold(pr.Head.SHA, target.HeadSHA) {
		return nil, completionInput(input, "blocked", "reviewed head changed to "+pr.Head.SHA+"; review the new revision before applying")
	}
	detail := fmt.Sprintf("%s/%s:%s -> %s:%s (%s)", pr.Head.Repo.Owner.Login, pr.Head.Repo.Name, pr.Head.Ref, target.Repository, pr.Base.Ref, pr.State)
	return pr, completionInput(input, "ready", detail)
}

func hasCompletionIdentity(pr *model.PullRequest, target model.PRCompletionTarget) bool {
	if pr == nil || pr.Number != target.Number || pr.Base.Ref == "" || !completionRepository(pr.Base.Repo, target.Repository) {
		return false
	}
	head := pr.Head
	if head.Ref == "" || head.Repo == nil || head.Repo.Name == "" || head.Repo.Owner.Login == "" || !reviewedSHA.MatchString(head.SHA) {
		return false
	}
	return pr.State == "closed" || (pr.State == "open" && pr.MergedAt == "")
}

func completionRepository(repo *model.Repository, target model.RepositoryRef) bool {
	return repo != nil && strings.EqualFold(repo.Owner.Login, target.Owner) && strings.EqualFold(repo.Name, target.Name)
}

func applyPRCompletion(ctx context.Context, service *review.Service, result *model.PRCompletion, before *model.PullRequest) error {
	current, evidence := completionPR(ctx, service, result.Target)
	evidence.Input = "merge_target_recheck"
	if evidence.State == "ready" && (current.State != "open" || !sameCompletionHead(before, current)) {
		evidence = completionInput(evidence.Input, "blocked", "PR lifecycle or head identity changed before submission")
	}
	result.Evidence = append(result.Evidence, evidence)
	deferCompletionRetirement(result)
	if evidence.State != "ready" {
		result.MergeState = "blocked"
		result.Next = "Inspect the target change and repeat the preview before attempting a merge."
		return fmt.Errorf("PR completion is blocked by the final target check")
	}

	result.MergeState = "unconfirmed"
	result.SubmissionState = "unconfirmed"
	commit, submitErr := service.MergePR(ctx, result.Target)
	if submitErr == nil {
		result.SubmissionState, result.MergeCommit = "confirmed", commit
	} else {
		result.Evidence = append(result.Evidence, completionInput("merge_submission", "unavailable", submitErr.Error()))
	}
	return reconcilePRCompletion(ctx, service, result, current, submitErr)
}

func sameCompletionHead(before, after *model.PullRequest) bool {
	return before.Head.Ref == after.Head.Ref && completionRepository(after.Head.Repo, model.RepositoryRef{
		Owner: before.Head.Repo.Owner.Login, Name: before.Head.Repo.Name,
	})
}

func reconcilePRCompletion(ctx context.Context, service *review.Service, result *model.PRCompletion, before *model.PullRequest, submitErr error) error {
	fresh, evidence := completionPR(ctx, service, result.Target)
	evidence.Input = "merge_reconciliation"
	if evidence.State == "ready" && (fresh.MergedAt == "" || !sameCompletionHead(before, fresh)) {
		evidence = completionInput(evidence.Input, "blocked", "the same PR revision and target are not confirmed merged")
	}
	result.Evidence = append(result.Evidence, evidence)
	if evidence.State != "ready" {
		result.Next = "Inspect the merged revision and destination on GitHub before retrying. Use --cleanup-only if the expected revision merged into the expected base."
		return errors.Join(fmt.Errorf("merge destination and lifecycle could not be verified"), submitErr)
	}

	result.MergeState = "merged"
	if submitErr != nil {
		result.MergeState = "observed_merged"
		submitErr = fmt.Errorf("the reviewed revision is merged, but this submission was not confirmed: %w", submitErr)
	}
	if result.Retirement == nil && result.WorktreePath != "" {
		result.Next = "Resolve the local preflight failure, then run --cleanup-only with the same target."
		return errors.Join(submitErr, fmt.Errorf("PR merged; local retirement preflight failed"))
	}
	retireErr := finishPRCompletion(ctx, result, fresh)
	if submitErr != nil && retireErr == nil {
		result.Next += " The requested submission remains unconfirmed. Do not submit this merge again."
	}
	return errors.Join(submitErr, retireErr)
}

func deferCompletionRetirement(result *model.PRCompletion) {
	if result.WorktreePath != "" {
		result.RetirementState = "deferred"
	}
}

func finishPRCompletion(ctx context.Context, result *model.PRCompletion, pr *model.PullRequest) error {
	result.Next = "PR merge is confirmed."
	if result.WorktreePath == "" {
		return nil
	}
	assessCompletionRetirement(ctx, result, pr, result.DryRun)
	switch result.RetirementState {
	case "planned":
		result.Next = "Apply with --cleanup-only and the same target to retire this checkout."
	case "completed":
		result.Next = "PR merge and worktree retirement are complete. The local branch was retained."
	default:
		result.Next = "Inspect the retirement outcome and use --cleanup-only with the same target after resolving the issue."
		if !result.DryRun {
			return fmt.Errorf("PR merged; worktree retirement did not complete")
		}
	}
	return nil
}

func assessCompletionRetirement(ctx context.Context, result *model.PRCompletion, pr *model.PullRequest, preview bool) {
	var expectedPath string
	if result.Retirement != nil {
		expectedPath = result.Retirement.Path
	}
	result.Retirement = nil
	repository, err := git.PRFetchRepository(ctx, result.SourceCheckout, result.Target.Repository.String())
	if err == nil {
		options := git.PRWorktreeOptions{
			Operation: "retire", Path: result.WorktreePath, Repository: repository, PullRequest: pr,
			DryRun: preview, RequireAssociation: true, ExpectedPath: expectedPath,
		}
		result.Retirement, err = git.NewWorktreeService(result.SourceCheckout).PRWorktree(ctx, options)
	}
	switch {
	case err != nil:
		result.RetirementState = "failed"
		result.Evidence = append(result.Evidence, completionInput("worktree_retirement", "unavailable", err.Error()))
	case result.Retirement.Decision == "keep":
		result.RetirementState = "kept"
	default:
		result.RetirementState = result.Retirement.State
	}
}
