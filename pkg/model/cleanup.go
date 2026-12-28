package model

// CleanupExecutionSchemaVersion identifies selected cleanup effects.
const CleanupExecutionSchemaVersion = "v1"

// CleanupMergeEvidence binds a fresh provider assessment to a local branch tip.
// It is inspection evidence, never a reusable authorization to delete a ref.
type CleanupMergeEvidence struct {
	PRObservation   string               `json:"pr_observation,omitempty" yaml:"pr_observation,omitempty"`
	RelatedPRs      []CleanupPRReference `json:"related_prs,omitempty" yaml:"related_prs,omitempty"`
	RelatedPRSearch string               `json:"related_pr_search,omitempty" yaml:"related_pr_search,omitempty"`
	State           string               `json:"state" yaml:"state"`
	Reason          string               `json:"reason" yaml:"reason"`
	Message         string               `json:"message" yaml:"message"`
	Repository      RepositoryRef        `json:"repository" yaml:"repository"`
	ObservedAt      string               `json:"observed_at" yaml:"observed_at"`
	PullRequest     *PullRequest         `json:"pull_request,omitempty" yaml:"pull_request,omitempty"`
}

// CleanupExecution records only explicitly selected branch effects. Retained
// branches are safe non-actions; failed effects require recovery before retry.
type CleanupExecution struct {
	LocalBranchesOnly bool                   `json:"local_branches_only,omitempty" yaml:"local_branches_only,omitempty"`
	SchemaVersion     string                 `json:"schema_version" yaml:"schema_version"`
	Selection         string                 `json:"selection,omitempty" yaml:"selection,omitempty"`
	DryRun            bool                   `json:"dry_run" yaml:"dry_run"`
	Results           []*CleanupBranchResult `json:"results" yaml:"results"`
}

// CleanupBranchResult records the immutable tips and observed cleanup effects.
type CleanupBranchResult struct {
	*CleanupExplanation `yaml:",inline,omitempty"`
	Name                string                `json:"name" yaml:"name"`
	SHA                 string                `json:"sha" yaml:"sha"`
	OriginSHA           string                `json:"origin_sha,omitempty" yaml:"origin_sha,omitempty"`
	Forced              bool                  `json:"forced" yaml:"forced"`
	State               string                `json:"state" yaml:"state"`
	Local               string                `json:"local" yaml:"local"`
	Origin              string                `json:"origin" yaml:"origin"`
	Worktree            string                `json:"worktree" yaml:"worktree"`
	WorktreePath        string                `json:"worktree_path,omitempty" yaml:"worktree_path,omitempty"`
	Reason              string                `json:"reason" yaml:"reason"`
	Recovery            string                `json:"recovery,omitempty" yaml:"recovery,omitempty"`
	Evidence            *CleanupMergeEvidence `json:"merge_evidence,omitempty" yaml:"merge_evidence,omitempty"`
}

// Cleanup date exclusions apply independently of merge evidence and force.
const (
	CleanupTipAtOrAfterCutoff = "tip_at_or_after_cutoff"
	CleanupTipDateUnavailable = "tip_committer_date_unavailable"
)

// ExcludedByDate reports whether the branch failed the optional tip date filter.
func (c *BranchCleanupCandidate) ExcludedByDate() bool {
	return c.Reason == CleanupTipAtOrAfterCutoff || c.Reason == CleanupTipDateUnavailable
}

// CleanupExplanation is read-only context for a cleanup decision.
type CleanupExplanation struct {
	OriginHistory  *CleanupHistory         `json:"origin_history,omitempty" yaml:"origin_history,omitempty"`
	NextStep       string                  `json:"next_step,omitempty" yaml:"next_step,omitempty"`
	LocalHistory   *CleanupHistory         `json:"local_history,omitempty" yaml:"local_history,omitempty"`
	PRHistory      *CleanupHistory         `json:"pr_history,omitempty" yaml:"pr_history,omitempty"`
	WorktreeStatus *CleanupWorktreeContent `json:"worktree_status,omitempty" yaml:"worktree_status,omitempty"`
}

// CleanupHistory compares the immutable local tip against a named reference or PR head.
type CleanupHistory struct {
	State         string   `json:"state" yaml:"state"`
	ComparedWith  string   `json:"compared_with" yaml:"compared_with"`
	ComparisonSHA string   `json:"comparison_sha,omitempty" yaml:"comparison_sha,omitempty"`
	Commits       []string `json:"commits,omitempty" yaml:"commits,omitempty"`
	Truncated     bool     `json:"truncated,omitempty" yaml:"truncated,omitempty"`
}

// CleanupWorktreeContent lists bounded paths from a read-only Git status.
type CleanupWorktreeContent struct {
	Path      string        `json:"path" yaml:"path"`
	State     string        `json:"state" yaml:"state"`
	Files     []CleanupFile `json:"files,omitempty" yaml:"files,omitempty"`
	Truncated bool          `json:"truncated,omitempty" yaml:"truncated,omitempty"`
}

// CleanupFile records a porcelain status entry and an optional rename source.
type CleanupFile struct {
	Path         string `json:"path" yaml:"path"`
	PreviousPath string `json:"previous_path,omitempty" yaml:"previous_path,omitempty"`
	Kind         string `json:"kind" yaml:"kind"`
	Status       string `json:"status" yaml:"status"`
}

// CleanupPRReference records a provider match that does not authorise cleanup.
type CleanupPRReference struct {
	Number   int    `json:"number" yaml:"number"`
	HeadRef  string `json:"head_ref,omitempty" yaml:"head_ref,omitempty"`
	HeadSHA  string `json:"head_sha,omitempty" yaml:"head_sha,omitempty"`
	Relation string `json:"relation" yaml:"relation"`
}
