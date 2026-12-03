package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRepoCreateWorkflow(t *testing.T) {
	for _, tc := range []struct {
		name, failure string
		dry, rename   bool
	}{
		{name: "preview", dry: true},
		{name: "preview rename", dry: true, rename: true},
		{name: "apply"},
		{name: "apply rename", rename: true},
		{name: "repository conflict", failure: "lookup"},
		{name: "origin conflict", failure: "origin"},
		{name: "create fails", failure: "repository"},
		{name: "origin fails", failure: "remote"},
		{name: "rename fails", failure: "rename", rename: true},
		{name: "push fails", failure: "publish"},
		{name: "upstream fails", failure: "upstream"},
		{name: "default fails", failure: "default"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := repoCreateFixture{t: t, failure: tc.failure}
			cmd := newRepoCmd(fake.run)
			var out bytes.Buffer
			cmd.SetOut(&out)
			args := []string{"create", "alice/project", "--visibility", "private", "--branch", "topic", "--default-branch", "main", "--format", "json"}
			if tc.dry {
				args = append(args, "--dry-run")
			} else {
				args = append(args, "--confirm")
			}
			if tc.rename {
				args = append(args, "--rename-local", "trunk")
			}
			cmd.SetArgs(args)
			err := cmd.Execute()
			var result repoCreateResult
			require.NoError(t, json.Unmarshal(out.Bytes(), &result))
			require.Equal(t, "https://github.com/alice/project.git", result.Origin)
			if tc.failure != "" {
				require.Error(t, err)
				require.NotEmpty(t, result.Recovery)
			} else {
				require.NoError(t, err)
			}
			if tc.dry || tc.failure == "lookup" || tc.failure == "origin" {
				require.Empty(t, fake.writes)
			} else if tc.failure != "" {
				require.Equal(t, tc.failure, fake.writes[len(fake.writes)-1])
			} else {
				require.Equal(t, "default", fake.writes[len(fake.writes)-1])
			}
		})
	}
}

const repoFixtureURL = "https://github.com/alice/project.git"
const repoFixtureResponse = `{"full_name":"alice/project","visibility":"private","default_branch":"main"}`

type repoCreateFixture struct {
	t       *testing.T
	failure string
	writes  []string
}

func (f *repoCreateFixture) run(_ context.Context, _ string, tool string, args ...string) (string, error) {
	if tool == "gh" {
		return f.provider(args)
	}
	switch args[0] {
	case "rev-parse":
		return "true", nil
	case "show-ref":
		return strings.Repeat("a", 40), nil
	case "check-ref-format":
		return args[2], nil
	case "for-each-ref":
		return "refs/heads/topic", nil
	case "config":
		return "", nil
	case "ls-remote":
		return repoFixtureURL, nil
	case "remote":
		return f.remote(args)
	case "branch":
		if args[1] == "-m" {
			return f.write("rename")
		}
		require.Contains(f.t, args, "--set-upstream-to=refs/remotes/origin/main")
		return f.write("upstream")
	case "push":
		require.Contains(f.t, args, strings.Repeat("a", 40)+":refs/heads/main")
		return f.write("publish")
	default:
		f.t.Fatalf("unexpected git arguments %v", args)
		return "", nil
	}
}

func (f *repoCreateFixture) remote(args []string) (string, error) {
	switch {
	case slices.Contains(args, "get-url"):
		return repoFixtureURL, nil
	case len(args) == 1 && f.failure == "origin":
		return "origin", nil
	case len(args) == 1:
		return "", nil
	default:
		return f.write("remote")
	}
}

func (f *repoCreateFixture) provider(args []string) (string, error) {
	switch {
	case args[1] == "user":
		return `{"login":"alice"}`, nil
	case slices.Contains(args, "--include") && f.failure == "lookup":
		return "HTTP/2.0 200 OK", nil
	case slices.Contains(args, "--include"):
		return "HTTP/2.0 404 Not Found", errors.New("not found")
	case slices.Contains(args, "POST"):
		require.Contains(f.t, args, "private=true")
		return f.write("repository")
	default:
		require.Contains(f.t, args, "default_branch=main")
		return f.write("default")
	}
}

func (f *repoCreateFixture) write(step string) (string, error) {
	f.writes = append(f.writes, step)
	if f.failure == step {
		return "", errors.New("write failed")
	}
	return repoFixtureResponse, nil
}

func TestRepoCreatePublishesSelectedCommitWithMappedUpstream(t *testing.T) {
	checkout, _ := mutationRepository(t)
	destination := t.TempDir()
	runMutationGit(t, destination, "init", "--bare")
	runMutationGit(t, checkout, "remote", "remove", "origin")
	runMutationGit(t, checkout, "branch", "topic")
	runMutationGit(t, checkout, "branch", "origin/main")
	runMutationGit(t, checkout, "tag", "unrelated")
	runMutationGit(t, checkout, "config", "push.followTags", "true")
	fake := repoCreateFixture{t: t}
	run := func(ctx context.Context, path, tool string, args ...string) (string, error) {
		switch {
		case tool == "gh":
			return fake.provider(args)
		case slices.Contains(args, "get-url"):
			return repoFixtureURL, nil
		case slices.Equal(args, []string{"remote", "add", "origin", repoFixtureURL}):
			args = []string{"remote", "add", "origin", destination}
		}
		return runRepoTool(ctx, path, tool, args...)
	}
	cmd := newRepoCmd(run)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"create", "alice/project", "--path", checkout, "--visibility", "private",
		"--branch", "topic", "--rename-local", "trunk", "--default-branch", "main", "--confirm"})
	require.NoError(t, cmd.Execute())
	require.Contains(t, out.String(), "[completed] Set trunk upstream to origin/main")
	require.Contains(t, out.String(), "[completed] Set GitHub default branch to main")
	ctx := context.Background()
	upstream, err := runRepoTool(ctx, checkout, "git", "rev-parse", "--symbolic-full-name", "trunk@{upstream}")
	require.NoError(t, err)
	require.Equal(t, "refs/remotes/origin/main", upstream)
	local, err := runRepoTool(ctx, checkout, "git", "rev-parse", "trunk")
	require.NoError(t, err)
	remote, err := runRepoTool(ctx, destination, "git", "show-ref")
	require.NoError(t, err)
	require.Equal(t, local+" refs/heads/main", remote)
	_, err = runRepoTool(ctx, checkout, "git", "rev-parse", "--verify", "refs/heads/topic")
	require.Error(t, err)
}

func TestRepoCreateRejectsAmbiguousArguments(t *testing.T) {
	for _, tc := range []struct {
		target, visibility, branch, format, want string
		modes                                    []string
	}{
		{"project", "private", "topic", "text", "owner/name", []string{"--dry-run"}},
		{"alice/project", "", "topic", "text", "--visibility", []string{"--dry-run"}},
		{"alice/project", "private", "", "text", "--branch", []string{"--dry-run"}},
		{"alice/project", "private", "topic", "text", "exactly one", nil},
		{"alice/project", "private", "topic", "text", "exactly one", []string{"--dry-run", "--confirm"}},
		{"alice/project", "private", "topic", "yaml", "--format", []string{"--dry-run"}},
	} {
		cmd := newRepoCmd(func(context.Context, string, string, ...string) (string, error) {
			t.Fatal("invalid invocation attempted I/O")
			return "", nil
		})
		cmd.SetArgs(append([]string{"create", tc.target, "--visibility", tc.visibility,
			"--branch", tc.branch, "--default-branch", "main", "--format", tc.format}, tc.modes...))
		require.ErrorContains(t, cmd.Execute(), tc.want)
	}
}

func TestRepoCreatePreflightBlocksUnsafeTargets(t *testing.T) {
	for _, tc := range []struct {
		args, response, want string
		err                  error
	}{
		{"rev-parse --is-inside-work-tree", "false", "Git working tree", nil},
		{"check-ref-format --branch topic", "different", "literal branch", nil},
		{"show-ref --verify --hash -- refs/heads/topic", "", "committed local branch", errors.New("missing")},
		{"for-each-ref --format=%(refname) refs/heads", "refs/heads/trunk/nested", "conflicts", nil},
		{"for-each-ref --format=%(refname) refs/heads", "", "inspect local branches", errors.New("unavailable")},
		{"remote", "", "inspect checkout remotes", errors.New("unavailable")},
		{"ls-remote --get-url " + repoFixtureURL, "https://example.org/other", "origin fetch URL", nil},
		{`config --null --get-regexp ^url\..*\.pushinsteadof$`, "url.ssh://other/.pushinsteadof\nhttps://github.com/\x00", "pushInsteadOf", nil},
		{`config --null --get-regexp ^url\..*\.pushinsteadof$`, "", "inspect origin push URL", errors.New("unavailable")},
		{"api user", "{}", "authenticated GitHub identity", nil},
		{"api repos/alice/project --include", "HTTP/2.0 403 Forbidden", "repository availability", errors.New("denied")},
		{"api orgs/alice", "", "accessible organization", errors.New("missing")},
	} {
		t.Run(tc.want, func(t *testing.T) {
			fake := repoCreateFixture{t: t}
			run := func(ctx context.Context, path, tool string, args ...string) (string, error) {
				joined := strings.Join(args, " ")
				if tc.args == joined {
					return tc.response, tc.err
				}
				if tc.args == "api orgs/alice" && joined == "api user" {
					return `{"login":"other"}`, nil
				}
				return fake.run(ctx, path, tool, args...)
			}
			cmd := newRepoCmd(run)
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetArgs([]string{"create", "alice/project", "--visibility", "private",
				"--branch", "topic", "--rename-local", "trunk", "--default-branch", "main", "--confirm"})
			require.ErrorContains(t, cmd.Execute(), tc.want)
			require.Contains(t, out.String(), "[failed] Check GitHub repository and local checkout")
			require.Contains(t, out.String(), "repeat --dry-run")
			require.Empty(t, fake.writes)
		})
	}
}

func TestRepoCreateValidatesActualGitHubWrites(t *testing.T) {
	for _, tc := range []struct{ step, response, want string }{
		{"repository", "{", "cannot verify"},
		{"repository", `{"full_name":"alice/project","visibility":"public"}`, "requested repository and visibility"},
		{"default", `{"full_name":"alice/project","visibility":"private","default_branch":"master"}`, "requested default branch"},
	} {
		r := repoCreateResult{Visibility: "private", DefaultBranch: "main"}
		require.ErrorContains(t, r.verifyGitHubWrite(tc.step, tc.response, "alice/project"), tc.want)
	}
	require.Equal(t, `'topic'"'"'s-branch'`, repoCreateShellArg("topic's-branch"))
}

func TestRepoCreateChecksPushTargetAgainBeforePublishing(t *testing.T) {
	fake := repoCreateFixture{t: t}
	run := func(ctx context.Context, path, tool string, args ...string) (string, error) {
		if slices.Contains(args, "get-url") {
			return "https://example.org/other", nil
		}
		return fake.run(ctx, path, tool, args...)
	}
	cmd := newRepoCmd(run)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"create", "alice/project", "--visibility", "private",
		"--branch", "topic", "--default-branch", "main", "--confirm"})
	require.ErrorContains(t, cmd.Execute(), "origin push URL changed")
	require.Equal(t, []string{"repository", "remote"}, fake.writes)
}

func TestRepoCreateRequiresExactLocalBranch(t *testing.T) {
	checkout, _ := mutationRepository(t)
	runMutationGit(t, checkout, "remote", "remove", "origin")
	runMutationGit(t, checkout, "tag", "refs/heads/missing")
	var contactedGitHub bool
	run := func(ctx context.Context, path, tool string, args ...string) (string, error) {
		if tool == "gh" {
			contactedGitHub = true
			return "", errors.New("unexpected GitHub call")
		}
		return runRepoTool(ctx, path, tool, args...)
	}
	cmd := newRepoCmd(run)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"create", "alice/project", "--path", checkout, "--visibility", "private",
		"--branch", "missing", "--default-branch", "main", "--confirm"})
	require.ErrorContains(t, cmd.Execute(), "select a committed local branch")
	require.False(t, contactedGitHub)
}
