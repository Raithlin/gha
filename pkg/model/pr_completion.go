package model

// PRCompletionSchemaVersion versions the command's structured result.
const PRCompletionSchemaVersion = "v1"

// PRCompletionTarget identifies the exact revision and merge operation.
type PRCompletionTarget struct {
	Repository RepositoryRef `json:"repository" yaml:"repository"`
	Number     int           `json:"number" yaml:"number"`
	Base       string        `json:"base" yaml:"base"`
	HeadSHA    string        `json:"head_sha" yaml:"head_sha"`
	Method     string        `json:"method" yaml:"method"`
}

// PRCompletionEvidence records a fresh provider decision or unavailable input.
type PRCompletionEvidence struct {
	Input     string `json:"input" yaml:"input"`
	State     string `json:"state" yaml:"state"`
	Freshness string `json:"freshness" yaml:"freshness"`
	Detail    string `json:"detail" yaml:"detail"`
}

// PRCompletion reports the provider merge and local retirement independently.
type PRCompletion struct {
	SchemaVersion   string                 `json:"schema_version" yaml:"schema_version"`
	Target          PRCompletionTarget     `json:"target" yaml:"target"`
	DryRun          bool                   `json:"dry_run" yaml:"dry_run"`
	CleanupOnly     bool                   `json:"cleanup_only" yaml:"cleanup_only"`
	SubmissionState string                 `json:"submission_state" yaml:"submission_state"`
	MergeState      string                 `json:"merge_state" yaml:"merge_state"`
	MergeCommit     string                 `json:"merge_commit,omitempty" yaml:"merge_commit,omitempty"`
	RetirementState string                 `json:"retirement_state" yaml:"retirement_state"`
	SourceCheckout  string                 `json:"source_checkout,omitempty" yaml:"source_checkout,omitempty"`
	WorktreePath    string                 `json:"worktree_path,omitempty" yaml:"worktree_path,omitempty"`
	Retirement      *PRWorktree            `json:"retirement,omitempty" yaml:"retirement,omitempty"`
	Evidence        []PRCompletionEvidence `json:"evidence" yaml:"evidence"`
	Next            string                 `json:"next" yaml:"next"`
}
