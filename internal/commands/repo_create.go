package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

const repoCreateSchemaVersion = "v1"

type repoCreateResult struct {
	SchemaVersion string           `json:"schema_version"`
	Owner         string           `json:"owner"`
	Name          string           `json:"name"`
	Visibility    string           `json:"visibility"`
	DefaultBranch string           `json:"default_branch"`
	Origin        string           `json:"origin"`
	Path          string           `json:"path"`
	SourceBranch  string           `json:"source_branch"`
	Commit        string           `json:"commit,omitempty"`
	RenameLocal   string           `json:"rename_local,omitempty"`
	DryRun        bool             `json:"dry_run"`
	Ready         bool             `json:"ready"`
	Steps         []repoCreateStep `json:"steps"`
	Recovery      string           `json:"recovery,omitempty"`
}

type repoCreateStep struct {
	Name    string `json:"name"`
	Effect  string `json:"effect"`
	Outcome string `json:"outcome"`
	Error   string `json:"error,omitempty"`
}

type repoCreateRun func(context.Context, string, string, ...string) (string, error)

func runRepoTool(ctx context.Context, dir, tool string, args ...string) (string, error) {
	if tool == "gh" {
		args = append(args, "--hostname", "github.com")
	}
	command := exec.CommandContext(ctx, tool, args...)
	command.Dir = dir
	data, err := command.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
	}
	return strings.TrimSpace(string(data)), err
}

func newRepoCmd(run repoCreateRun) *cobra.Command {
	var options repoCreateResult
	var format string
	var confirm bool
	root := &cobra.Command{Use: "repo", Short: "Coordinate GitHub repository workflows", SilenceUsage: true, SilenceErrors: true}
	create := &cobra.Command{
		Use: "create <owner/name>", Short: "Create a GitHub repository and publish a selected local branch",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRepoCreate(cmd, run, options, args[0], format, confirm)
		},
	}
	flags := create.Flags()
	flags.StringVar(&options.Path, "path", ".", "Local checkout")
	flags.StringVar(&options.Visibility, "visibility", "", "GitHub repository visibility (private or public)")
	flags.StringVar(&options.SourceBranch, "branch", "", "Committed local branch to publish")
	flags.StringVar(&options.DefaultBranch, "default-branch", "", "GitHub branch to publish and make default")
	flags.StringVar(&options.RenameLocal, "rename-local", "", "Explicitly rename the selected local branch to this name")
	flags.StringVarP(&format, "format", "f", "text", "Output format (text, json)")
	flags.BoolVar(&options.DryRun, "dry-run", false, "Run preflight and preview all effects without writing")
	flags.BoolVar(&confirm, "confirm", false, "Apply the planned changes")
	root.AddCommand(create)
	return root
}

var repoOwnerPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}$`)
var repoNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)

func runRepoCreate(cmd *cobra.Command, run repoCreateRun, result repoCreateResult, target, format string, confirm bool) error {
	result.Owner, result.Name, _ = strings.Cut(target, "/")
	if !repoOwnerPattern.MatchString(result.Owner) || !repoNamePattern.MatchString(result.Name) || result.Name == "." || result.Name == ".." || strings.HasSuffix(strings.ToLower(result.Name), ".git") {
		return fmt.Errorf("use an explicit GitHub owner/name")
	}
	if result.Visibility != "private" && result.Visibility != "public" {
		return fmt.Errorf("--visibility must be private or public")
	}
	if result.SourceBranch == "" || result.DefaultBranch == "" {
		return fmt.Errorf("--branch and --default-branch are required")
	}
	if result.DryRun == confirm {
		return fmt.Errorf("choose exactly one of --dry-run or --confirm")
	}
	if format != "text" && format != "json" {
		return fmt.Errorf("--format must be text or json")
	}
	git := func(args ...string) (string, error) { return run(cmd.Context(), result.Path, "git", args...) }
	gh := func(args ...string) (string, error) { return run(cmd.Context(), result.Path, "gh", args...) }
	err := result.execute(git, gh)
	if renderErr := result.render(cmd, format); renderErr != nil {
		return renderErr
	}
	return err
}

type repoTool func(...string) (string, error)

func (r *repoCreateResult) preflight(git, gh repoTool) (string, error) {
	inside, err := git("rev-parse", "--is-inside-work-tree")
	if err != nil || inside != "true" {
		return "", fmt.Errorf("select a Git working tree with --path")
	}
	for _, name := range []string{r.SourceBranch, r.DefaultBranch, r.RenameLocal} {
		if name == "" {
			continue
		}
		if checked, err := git("check-ref-format", "--branch", name); err != nil || checked != name {
			return "", fmt.Errorf("invalid literal branch name %q", name)
		}
	}
	r.Commit, err = git("show-ref", "--verify", "--hash", "--", "refs/heads/"+r.SourceBranch)
	if err != nil {
		return "", fmt.Errorf("select a committed local branch with --branch: %w", err)
	}
	if err := r.checkLocalTargets(git); err != nil {
		return "", err
	}
	return r.checkGitHubTarget(gh)
}

func (r *repoCreateResult) checkLocalTargets(git repoTool) error {
	if r.RenameLocal != "" {
		refs, err := git("for-each-ref", "--format=%(refname)", "refs/heads")
		if err != nil {
			return fmt.Errorf("inspect local branches: %w", err)
		}
		target := "refs/heads/" + r.RenameLocal
		for _, ref := range strings.Fields(refs) {
			if ref == target || strings.HasPrefix(ref, target+"/") || strings.HasPrefix(target, ref+"/") {
				return fmt.Errorf("local branch %q conflicts with %q", r.RenameLocal, ref)
			}
		}
	}
	remotes, err := git("remote")
	if err != nil {
		return fmt.Errorf("inspect checkout remotes: %w", err)
	}
	if slices.Contains(strings.Fields(remotes), "origin") {
		return fmt.Errorf("origin already exists")
	}
	fetchURL, err := git("ls-remote", "--get-url", r.Origin)
	if err != nil || fetchURL != r.Origin {
		return fmt.Errorf("origin fetch URL differs from the planned HTTPS target")
	}
	return r.checkPushRewrite(git)
}

func (r *repoCreateResult) checkPushRewrite(git repoTool) error {
	rules, err := git("config", "--null", "--get-regexp", `^url\..*\.pushinsteadof$`)
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return fmt.Errorf("inspect origin push URL rewrite rules: %w", err)
	}
	for _, rule := range strings.Split(rules, "\x00") {
		_, prefix, found := strings.Cut(rule, "\n")
		if found && strings.HasPrefix(r.Origin, prefix) {
			return fmt.Errorf("a Git pushInsteadOf rule rewrites the planned HTTPS origin")
		}
	}
	return nil
}

func (r *repoCreateResult) checkGitHubTarget(gh repoTool) (string, error) {
	target := r.Owner + "/" + r.Name
	identity, err := gh("api", "user")
	var user struct{ Login string }
	if err != nil || json.Unmarshal([]byte(identity), &user) != nil || user.Login == "" {
		return "", fmt.Errorf("resolve authenticated GitHub identity using gh")
	}
	response, err := gh("api", "repos/"+target, "--include")
	if err == nil {
		return "", fmt.Errorf("GitHub repository %s already exists", target)
	}
	status := strings.Fields(strings.SplitN(response, "\n", 2)[0])
	if len(status) < 2 || !strings.HasPrefix(status[0], "HTTP/") || status[1] != "404" {
		return "", fmt.Errorf("check GitHub repository availability: %w", err)
	}
	if strings.EqualFold(user.Login, r.Owner) {
		return "user/repos", nil
	}
	if _, err := gh("api", "orgs/"+r.Owner); err != nil {
		return "", fmt.Errorf("target owner must be the authenticated user or an accessible organization: %w", err)
	}
	return "orgs/" + r.Owner + "/repos", nil
}

func (r *repoCreateResult) execute(git, gh repoTool) error {
	target := r.Owner + "/" + r.Name
	r.Origin = "https://github.com/" + target + ".git"
	source := r.SourceBranch
	r.Steps = []repoCreateStep{
		{Name: "preflight", Effect: "Check GitHub repository and local checkout", Outcome: "planned"},
		{Name: "repository", Effect: "Create " + r.Visibility + " GitHub repository " + target, Outcome: "planned"},
		{Name: "remote", Effect: "Add local origin at " + r.Origin, Outcome: "planned"},
		{Name: "rename", Effect: "Keep local branch " + source, Outcome: "skipped"},
	}
	if r.RenameLocal != "" {
		r.Steps[3] = repoCreateStep{Name: "rename", Effect: "Rename " + source + " to " + r.RenameLocal, Outcome: "planned"}
		source = r.RenameLocal
	}
	r.Steps = append(r.Steps,
		repoCreateStep{Name: "publish", Effect: "Push selected commit to origin/" + r.DefaultBranch, Outcome: "planned"},
		repoCreateStep{Name: "upstream", Effect: "Set " + source + " upstream to origin/" + r.DefaultBranch, Outcome: "planned"},
		repoCreateStep{Name: "default", Effect: "Set GitHub default branch to " + r.DefaultBranch, Outcome: "planned"},
	)
	endpoint, err := r.preflight(git, gh)
	if err != nil {
		return r.fail(0, err, "Resolve the reported conflict or unavailable check, then repeat --dry-run.")
	}
	r.Steps[0].Outcome = "completed"
	r.Ready = true
	if r.DryRun {
		return nil
	}
	return r.apply(git, gh, endpoint, target, source)
}

func (r *repoCreateResult) apply(git, gh repoTool, endpoint, target, source string) error {
	type mutation struct {
		tool     repoTool
		args     []string
		recovery string
	}
	private := "private=" + fmt.Sprint(r.Visibility == "private")
	publishRef := r.Commit + ":refs/heads/" + r.DefaultBranch
	repoURL := "https://github.com/" + target
	defaultCommand := "gh repo edit " + repoURL + " --default-branch " + repoCreateShellArg(r.DefaultBranch)
	actions := []mutation{
		{gh, []string{"api", endpoint, "--method", "POST", "-f", "name=" + r.Name, "-F", private},
			"Check gh repo view " + repoURL + " before retrying. If the repository was created, verify its ownership and visibility and continue with origin setup."},
		{git, []string{"remote", "add", "origin", r.Origin},
			"GitHub repository created. Inspect git remote -v. If origin is absent, add it with git remote add origin " + r.Origin + ", then continue with the remaining steps."},
		{git, []string{"branch", "-m", r.SourceBranch, r.RenameLocal},
			"Repository and origin created. Inspect git branch --list, then finish the requested rename before publishing."},
		{git, []string{"push", "--no-tags", "--no-follow-tags", "--no-mirror", "--recurse-submodules=no", "--force-with-lease=refs/heads/" + r.DefaultBranch + ":", "origin", publishRef},
			"Inspect git ls-remote --heads origin and git branch -vv. If the remote branch matches the planned commit, configure its upstream locally. If it is absent, correct the push failure and retry the exact refspec " + repoCreateShellArg(publishRef) + ". Then run " + defaultCommand + "."},
		{git, []string{"branch", "--set-upstream-to=refs/remotes/origin/" + r.DefaultBranch, source},
			"Branch published. Inspect git branch -vv, then run git branch --set-upstream-to=" + repoCreateShellArg("refs/remotes/origin/"+r.DefaultBranch) + " " + repoCreateShellArg(source) + " and " + defaultCommand + "."},
		{gh, []string{"api", "repos/" + target, "--method", "PATCH", "-f", "default_branch=" + r.DefaultBranch},
			"Branch published and upstream configured. Verify the default with gh repo view " + repoURL + " --json defaultBranchRef. If needed, run " + defaultCommand + "."},
	}
	for i, action := range actions {
		step := i + 1
		if r.Steps[step].Outcome == "skipped" {
			continue
		}
		if r.Steps[step].Name == "publish" {
			url, err := git("remote", "get-url", "--push", "--all", "origin")
			if err != nil || url != r.Origin {
				return r.fail(step, fmt.Errorf("origin push URL changed after preflight"), "Restore or verify the intended origin before pushing any commit.")
			}
		}
		response, err := action.tool(action.args...)
		if err == nil {
			err = r.verifyGitHubWrite(r.Steps[step].Name, response, target)
		}
		if err != nil {
			return r.fail(step, err, action.recovery)
		}
		r.Steps[step].Outcome = "completed"
	}
	return nil
}

func repoCreateShellArg(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func (r *repoCreateResult) verifyGitHubWrite(step, response, target string) error {
	if step != "repository" && step != "default" {
		return nil
	}
	var repo struct {
		FullName      string `json:"full_name"`
		Visibility    string `json:"visibility"`
		DefaultBranch string `json:"default_branch"`
	}
	if err := json.Unmarshal([]byte(response), &repo); err != nil {
		return fmt.Errorf("cannot verify GitHub response: %w", err)
	}
	if !strings.EqualFold(repo.FullName, target) || repo.Visibility != r.Visibility {
		return fmt.Errorf("GitHub response does not match the requested repository and visibility")
	}
	if step == "default" && repo.DefaultBranch != r.DefaultBranch {
		return fmt.Errorf("GitHub did not confirm the requested default branch")
	}
	return nil
}

func (r *repoCreateResult) fail(step int, err error, recovery string) error {
	r.Steps[step].Outcome = "failed"
	r.Steps[step].Error = err.Error()
	for i := step + 1; i < len(r.Steps); i++ {
		if r.Steps[i].Outcome == "planned" {
			r.Steps[i].Outcome = "not_run"
		}
	}
	r.Recovery = recovery
	return fmt.Errorf("repository creation %s: %w", r.Steps[step].Name, err)
}

func (r *repoCreateResult) render(cmd *cobra.Command, format string) error {
	w := cmd.OutOrStdout()
	if format == "json" {
		return json.NewEncoder(w).Encode(r)
	}
	var report strings.Builder
	fmt.Fprintf(&report, "%s/%s (%s)\nCheckout: %s\nOrigin: %s\nDefault branch: %s\nSource: %s %s\nDry run: %t\nPreflight ready: %t\n",
		r.Owner, r.Name, r.Visibility, r.Path, r.Origin, r.DefaultBranch, r.SourceBranch, r.Commit, r.DryRun, r.Ready)
	for _, step := range r.Steps {
		fmt.Fprintf(&report, "[%s] %s\n", step.Outcome, step.Effect)
		if step.Error != "" {
			fmt.Fprintln(&report, step.Error)
		}
	}
	if r.Recovery != "" {
		fmt.Fprintln(&report, r.Recovery)
	}
	_, err := fmt.Fprint(w, report.String())
	return err
}
