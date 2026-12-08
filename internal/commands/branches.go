package commands

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/raithlin/gha/internal/branch"
	"github.com/raithlin/gha/internal/git"
	"github.com/raithlin/gha/internal/output"
	"github.com/raithlin/gha/pkg/model"
)

// newBranchesCmd constructs the branch inventory command.
func newBranchesCmd(service *branch.Service) *cobra.Command {
	var format string
	var path string
	var limit int
	var refreshOrigin bool
	var dryRun bool

	command := &cobra.Command{
		Use:   "branches",
		Short: "Inspect local and origin branches",
		Long: `Inspect local branches and the remote-tracking branches for origin without changing Git state by default.

The command reads the current Git repository, or the checkout supplied with
		--path. --limit applies independently to the local and origin branch lists.

--refresh-origin explicitly fetches and prunes origin. Review its no-write plan
with --dry-run to inspect the plan; otherwise the refresh runs.`,
		Args: noArgsWithFormat(&format),
		RunE: func(cmd *cobra.Command, _ []string) error {
			outputFormat, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			if limit < 1 || limit > 100 {
				return renderCommandError(cmd, outputFormat, "invalid_argument", fmt.Errorf("limit must be between 1 and 100"))
			}
			if !refreshOrigin && dryRun {
				return renderCommandError(cmd, outputFormat, "invalid_argument", fmt.Errorf("--dry-run requires --refresh-origin"))
			}
			inventoryService := service
			if path != "" {
				if inventoryService == nil {
					inventoryService = branch.NewService(git.NewBranchLister(path))
				} else {
					inventoryService = inventoryService.WithLister(git.NewBranchLister(path))
				}
			}
			var inventory *model.BranchInventory
			if refreshOrigin {
				inventory, err = inventoryService.RefreshOrigin(cmd.Context(), limit, dryRun)
			} else {
				inventory, err = inventoryService.Inventory(cmd.Context(), limit)
			}
			if err != nil {
				return renderCommandError(cmd, outputFormat, "branch_inventory_failed", err)
			}
			return output.BranchInventory(cmd.OutOrStdout(), outputFormat, inventory)
		},
	}
	command.SilenceUsage = true
	command.SilenceErrors = true

	command.Flags().StringVarP(&format, "format", "f", "text", "Output format (text, json, yaml)")
	command.Flags().StringVar(&path, "path", "", "Local Git checkout to inspect")
	command.Flags().IntVarP(&limit, "limit", "l", 30, "Maximum branches to return per source (1-100)")
	command.Flags().BoolVar(&refreshOrigin, "refresh-origin", false, "Fetch and prune origin before listing branches")
	command.Flags().BoolVar(&dryRun, "dry-run", false, "Show the origin refresh plan without fetching")
	command.AddCommand(newBranchesCleanupCmd(service))
	return command
}

func newBranchesCleanupCmd(services ...*branch.Service) *cobra.Command {
	var format string
	var path string
	var base string
	var limit int
	var mergedPRs bool
	var all bool
	var before string
	command := &cobra.Command{
		Use:     "cleanup",
		Short:   "Review bounded local branch cleanup candidates",
		Example: "  gha branches cleanup --all --base main --before 2026-06-08",
		Long: `Review local branches without changing Git or origin.

A branch is a cleanup candidate only when its tip is reachable from --base.
Without --base, GHA uses the cached origin/HEAD branch and requires that branch
to exist locally. Provider safety is not inferred and this command does not
delete any branch. --before YYYY-MM-DD also requires the local tip's committer
date to be strictly earlier than that date in the local timezone.

With --merged-prs, query fresh PR evidence from the checkout's fetch origin.
Candidates require one merged PR whose repository, base, head branch and exact
head commit match the local tip. This recognises squash and rebase merges.
Reused names, unavailable evidence and checked-out branches are retained.
Each branch lookup reads at most two PR identities and one PR detail. --limit
bounds the number of local branches reviewed and defaults to 30. Use --all to
review every local branch. Choose either --all or an explicit --limit. No
fetch or write occurs.`,
		Args: noArgsWithFormat(&format),
		RunE: func(cmd *cobra.Command, _ []string) error {
			outputFormat, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			cutoff, err := parseCleanupBefore(cmd, before)
			if err != nil {
				return renderCommandError(cmd, outputFormat, "invalid_argument", err)
			}
			if all && cmd.Flags().Changed("limit") {
				return renderCommandError(cmd, outputFormat, "invalid_argument", fmt.Errorf("cannot combine --all with --limit"))
			}
			lister := git.NewBranchLister(path).WithCleanupBefore(cutoff)
			reviewLimit := limit
			if all {
				names, err := lister.CleanupBranchNames(cmd.Context())
				if err != nil {
					return renderCommandError(cmd, outputFormat, "branch_cleanup_failed", err)
				}
				lister = lister.WithCleanupSelection(names)
				reviewLimit = max(1, len(names))
			}
			var service *branch.Service
			if len(services) > 0 {
				service = services[0]
			}
			service = service.WithLister(lister)
			var repository model.RepositoryRef
			var repositoryError error
			if mergedPRs {
				repository, repositoryError = git.PRFetchRepository(cmd.Context(), path, "")
			}
			cleanup, err := service.Cleanup(cmd.Context(), base, reviewLimit, repository, repositoryError, mergedPRs)
			if err != nil {
				return renderCommandError(cmd, outputFormat, "branch_cleanup_failed", err)
			}
			return output.BranchCleanup(cmd.OutOrStdout(), outputFormat, cleanup)
		},
	}
	command.SilenceUsage = true
	command.SilenceErrors = true
	command.Flags().StringVarP(&format, "format", "f", "text", "Output format (text, json, yaml)")
	command.Flags().StringVar(&path, "path", "", "Local Git checkout to inspect")
	command.Flags().StringVar(&base, "base", "", "Local branch that candidate tips must be reachable from")
	command.Flags().IntVarP(&limit, "limit", "l", 30, "Maximum local branches to review (at least 1)")
	command.Flags().BoolVar(&all, "all", false, "Review every local branch; cannot combine with --limit")
	command.Flags().StringVar(&before, "before", "", cleanupBeforeHelp)
	command.Flags().BoolVar(&mergedPRs, "merged-prs", false, "Require fresh merged-PR evidence matching each exact local branch tip")
	var service *branch.Service
	if len(services) > 0 {
		service = services[0]
	}
	command.AddCommand(newCleanupApplyCmd(service))
	return command
}

const cleanupBeforeHelp = "Require a tip committer date strictly before the local date `YYYY-MM-DD`"

func parseCleanupBefore(cmd *cobra.Command, value string) (*time.Time, error) {
	if !cmd.Flags().Changed("before") {
		return nil, nil
	}
	cutoff, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return nil, fmt.Errorf("--before %q must be a valid calendar date in YYYY-MM-DD format", value)
	}
	return &cutoff, nil
}
