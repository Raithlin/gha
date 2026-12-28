package commands

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raithlin/gha/pkg/model"
)

func TestCapabilitiesCommandProvidesCompleteVersionedInventory(t *testing.T) {
	root := NewRootCmd(nil, nil, nil)
	var output bytes.Buffer
	root.SetOut(&output)
	root.SetArgs([]string{"capabilities", "--format", "json"})

	require.NoError(t, root.Execute())
	var capabilities model.Capabilities
	require.NoError(t, json.Unmarshal(output.Bytes(), &capabilities))
	assert.Equal(t, model.CapabilitiesSchemaVersion, capabilities.SchemaVersion)
	require.Len(t, capabilities.Commands, 34)
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "branches cleanup apply <branch...>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.CleanupExecutionSchemaVersion, Notes: "Cleans named branches or all local branches with --all, including eligible linked worktrees. --all --local-branches-only deletes local refs while retaining linked worktrees and their checked-out branches. Other local/origin targets remain explicit and deleted origin refs report absent. --dry-run previews; named --force requires exact branch-name confirmation. Optional --before YYYY-MM-DD requires the local tip committer date to precede the cutoff in the local timezone. Revalidates each branch and reports partial effects and recovery."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "update", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.GuidanceUpdateSchemaVersion, Notes: "Discovers the latest published GHA release (including prereleases) and refreshes guidance for recorded agent installations only when the skill's declared GHA capabilities are available in this executable; --dry-run previews, incompatible skills are preserved, and the executable is not updated."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "agent install", Status: "available", ReadOnly: false, Notes: "Installs bundled gha skills and guidance. Interactive terminals offer harness selection and destination preview. Noninteractive runs detect configured harnesses. --agent selects explicitly, --binary-only skips setup, and --dry-run previews without prompting or writing."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "agent list", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.AgentInstallationListSchemaVersion, Notes: "Lists harnesses recorded as configured by GHA, managed destinations, and whether guidance and skill files are present or modified; does not detect unconfigured harnesses."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "agent uninstall", Status: "available", ReadOnly: false, Notes: "Removes GHA-managed guidance and skills for selected configured agents while retaining destinations shared by other configured agents; accepts comma-separated agents; --dry-run previews without writing."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "releases", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.ReleaseListSchemaVersion, Notes: "Bounded listing of published releases; drafts are excluded."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "release create-notes --since <timestamp>", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.ReleaseNotesSchemaVersion, Notes: "Generates bounded local release notes; does not publish a GitHub release."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "release publish <version>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: "v1", Notes: "Preflights the default-branch commit, tags, checks, release workflow, and opted-in reviewed notes; --dry-run previews without publishing."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "release status <tag>", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: "v1", Notes: "Correlates a remote tag and exact commit with a bounded workflow run and hosted release; --wait returns partial observations on timeout or cancellation."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "release assets <tag>", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: "v1", Notes: "Lists a bounded hosted release asset inventory with explicit completeness and provider digests."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "release verify <tag>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: "v1", Notes: "Downloads assets into an explicit existing directory and verifies provider SHA-256 digests and optional SHA256SUMS; --dry-run previews destinations."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "version", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.VersionInfoSchemaVersion, Notes: "Identifies the installed build version, commit, and build time."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "pr prepare", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.PullRequestPreparationSchemaVersion, Notes: "Drafts a title and description from bounded local commits and changed files; reports source signals and provider preflight."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "branches", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.BranchInventorySchemaVersion, Notes: "Bounded branch inventory; origin refresh is explicit and --dry-run previews the fetch."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "worktrees", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.WorktreeInventorySchemaVersion, Notes: "Bounded local inventory of registered worktrees, checkout status, branch, lock, and prune state."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "worktree add <path>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.WorktreeMutationSchemaVersion, Notes: "Adds a linked worktree for an existing local branch or an explicitly created branch; --dry-run previews, otherwise it executes."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "worktree remove <path>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.WorktreeMutationSchemaVersion, Notes: "Removes only a registered, clean, unlocked linked worktree; --dry-run previews, otherwise it executes with Git safety checks."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "branches cleanup", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.BranchCleanupSchemaVersion, Notes: "Read-only local cleanup review. Use --all for every local branch or --limit to set the review size (default 30). Optional --before YYYY-MM-DD requires the local tip committer date to precede the cutoff in the local timezone. --merged-prs requires fresh repository and exact PR head evidence across merge strategies and previews linked-worktree retirement safety without writes."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "pr create", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.PullRequestPreparationSchemaVersion, Notes: "Runs the pull request preflight; --dry-run previews without creating."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "pr complete <number>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.PRCompletionSchemaVersion, Notes: "Requires explicit --repo, --base, --head-sha and --method. Executes by default; --dry-run previews. Optional --path and --worktree for retirement with --cleanup-only recovery."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "analyze", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.RepositoryAnalysisSchemaVersion, Notes: "Offline local Git worktree, history, storage, and largest-file analysis."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "branch show <name>", Status: "available", ReadOnly: true, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.BranchInspectionSchemaVersion, Notes: "Single-branch inspection with explicit provider safety signals."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "branch create <name>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.BranchMutationSchemaVersion, Notes: "Validates the start commit and local ref collision; --publish also checks origin refs and write target; --dry-run runs the preflight without writing. Execution failures return BranchMutation effects on stdout, diagnostics on stderr, and a nonzero exit."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "branch publish <name>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.BranchPublicationSchemaVersion, Notes: "Preflights an existing local branch; explicit provider permission denial blocks publication, while unavailable permission is verified by the Git push; --dry-run previews without publishing."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "branch rename <old> <new>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.BranchMutationSchemaVersion, Notes: "Validates local refs and selected origin refs; origin writes require provider safety unless --force and atomic push support; --dry-run runs the same preflight without writing. Execution failures return BranchMutation effects on stdout, diagnostics on stderr, and a nonzero exit."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "branch delete <name>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.BranchMutationSchemaVersion, Notes: "Requires explicit local/origin target; validates selected refs and local/provider safety; --force overrides documented guardrails; --dry-run runs the same preflight without writing. Execution failures return BranchMutation effects including checkout_state on stdout, diagnostics on stderr, and a nonzero exit."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "repo create <owner/name>", Status: "available", ReadOnly: false, Formats: []string{"text", "json"}, SchemaVersion: repoCreateSchemaVersion, Notes: "Preflights GitHub and the checkout, previews exact effects with --dry-run, and requires --confirm to create, publish and set upstream. Local rename is opt-in."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "tag publish <name>", Status: "available", ReadOnly: false, Formats: []string{"text", "json", "yaml"}, SchemaVersion: model.TagPublicationSchemaVersion, Notes: "Creates a tag at a selected commit and pushes that exact ref; --dry-run previews without writing."})
	assert.Contains(t, capabilities.Commands, model.Capability{Command: "dashboard", Status: "unavailable", ReadOnly: true, Notes: "The TUI dashboard is not implemented in this build."})
}

func TestDashboardFailsExplicitlyInsteadOfPretendingToLaunch(t *testing.T) {
	root := NewRootCmd(nil, nil, nil)
	root.SetArgs([]string{"dashboard"})

	err := root.Execute()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "dashboard is unavailable")
}
