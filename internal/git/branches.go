package git

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/raithlin/gha/pkg/model"
)

// BranchLister reads local and origin remote-tracking branches from a Git worktree.
type BranchLister struct {
	workdir          string
	cleanupSelection []string
	cleanupBefore    *time.Time
}

// NewBranchLister creates a lister rooted at workdir. An empty workdir uses the
// current directory.
func NewBranchLister(workdir string) *BranchLister {
	return &BranchLister{workdir: workdir}
}

// List returns at most limit branches from each source without changing Git state.
func (l *BranchLister) List(ctx context.Context, limit int) (*model.BranchInventory, error) {
	current, err := l.run(ctx, "branch", "--show-current")
	if err != nil {
		return nil, fmt.Errorf("read current branch: %w", err)
	}
	local, err := l.listLocal(ctx, strings.TrimSpace(current), limit)
	if err != nil {
		return nil, err
	}
	origin, originConfigured, err := l.originURL(ctx)
	if err != nil {
		return nil, err
	}
	originBranches, originTruncated, err := l.listOrigin(ctx, limit)
	if err != nil {
		return nil, err
	}

	originState := "cached"
	if !originConfigured {
		originState = "absent"
		if len(originBranches) > 0 {
			originState = "unconfigured_cached"
		}
	}

	return &model.BranchInventory{
		SchemaVersion:   model.BranchInventorySchemaVersion,
		Limit:           limit,
		Origin:          sanitizeRemoteURL(origin),
		OriginState:     originState,
		OriginRefresh:   model.OriginRefresh{State: "not_requested"},
		Local:           local.branches,
		LocalTruncated:  local.truncated,
		OriginBranches:  originBranches,
		OriginTruncated: originTruncated,
	}, nil
}

// RefreshOrigin explicitly fetches and prunes origin before listing branches.
// A dry run returns the existing cached inventory and never contacts origin.
func (l *BranchLister) RefreshOrigin(ctx context.Context, limit int, dryRun bool) (*model.BranchInventory, error) {
	_, configured, err := l.originURL(ctx)
	if err != nil {
		return nil, err
	}
	if !configured {
		return nil, fmt.Errorf("origin is not configured")
	}

	if dryRun {
		inventory, err := l.List(ctx, limit)
		if err != nil {
			return nil, err
		}
		inventory.OriginRefresh = model.OriginRefresh{State: "planned"}
		return inventory, nil
	}

	if _, err := l.run(ctx, "fetch", "--prune", "origin"); err != nil {
		return nil, fmt.Errorf("refresh origin: %w", err)
	}
	inventory, err := l.List(ctx, limit)
	if err != nil {
		return nil, err
	}
	inventory.OriginState = "refreshed"
	inventory.OriginRefresh = model.OriginRefresh{State: "completed"}
	return inventory, nil
}

// Inspect returns the local and cached-origin views of one explicitly selected
// branch. It does not contact origin or change Git state.
func (l *BranchLister) Inspect(ctx context.Context, name string) (*model.BranchInspection, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("branch name must not be empty")
	}
	current, err := l.run(ctx, "branch", "--show-current")
	if err != nil {
		return nil, fmt.Errorf("read current branch: %w", err)
	}
	origin, originConfigured, err := l.originURL(ctx)
	if err != nil {
		return nil, err
	}

	local, err := l.inspectLocal(ctx, name, strings.TrimSpace(current))
	if err != nil {
		return nil, err
	}
	originBranch, err := l.inspectOrigin(ctx, name)
	if err != nil {
		return nil, err
	}
	if local == nil && originBranch == nil {
		return nil, fmt.Errorf("branch %q was not found locally or in cached origin refs", name)
	}

	originState := "cached"
	if !originConfigured {
		originState = "absent"
		if originBranch != nil {
			originState = "unconfigured_cached"
		}
	}
	return &model.BranchInspection{
		SchemaVersion: model.BranchInspectionSchemaVersion,
		Name:          name,
		Origin:        sanitizeRemoteURL(origin),
		OriginState:   originState,
		Local:         local,
		OriginBranch:  originBranch,
	}, nil
}

type listedBranches struct {
	branches  []*model.Branch
	truncated bool
}

func (l *BranchLister) listLocal(ctx context.Context, current string, limit int) (listedBranches, error) {
	output, err := l.run(ctx, "for-each-ref", "--format=%(refname:lstrip=2)\t%(objectname)\t%(upstream:short)\t%(upstream)", "refs/heads")
	if err != nil {
		return listedBranches{}, fmt.Errorf("list local branches: %w", err)
	}
	branches := make([]*model.Branch, 0)
	for _, line := range lines(output) {
		if len(branches) == limit {
			return listedBranches{branches: branches, truncated: true}, nil
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			return listedBranches{}, fmt.Errorf("parse local branch %q", line)
		}
		branch := &model.Branch{Name: fields[0], SHA: fields[1], Current: fields[0] == current, Upstream: fields[2], DivergenceState: "not_tracked"}
		l.populateDivergence(ctx, branch, fields[3])

		branches = append(branches, branch)
	}
	return listedBranches{branches: branches}, nil
}

func (l *BranchLister) listOrigin(ctx context.Context, limit int) ([]*model.Branch, bool, error) {
	output, err := l.run(ctx, "for-each-ref", "--format=%(refname:strip=3)\t%(objectname)", "refs/remotes/origin")
	if err != nil {
		return nil, false, fmt.Errorf("list origin branches: %w", err)
	}
	branches := make([]*model.Branch, 0)
	for _, line := range lines(output) {
		fields := strings.Split(line, "\t")
		if len(fields) != 2 {
			return nil, false, fmt.Errorf("parse origin branch %q", line)
		}
		if fields[0] == "HEAD" {
			continue
		}
		if len(branches) == limit {
			return branches, true, nil
		}
		branches = append(branches, &model.Branch{Name: fields[0], SHA: fields[1], DivergenceState: "not_applicable"})
	}
	return branches, false, nil
}

func (l *BranchLister) inspectLocal(ctx context.Context, name, current string) (*model.Branch, error) {
	output, err := l.run(ctx, "for-each-ref", "--format=%(refname:lstrip=2)\t%(objectname)\t%(upstream:short)\t%(upstream)", "refs/heads/"+name)
	if err != nil {
		return nil, fmt.Errorf("inspect local branch: %w", err)
	}
	entries := lines(output)
	var branch *model.Branch
	var upstreamRef string
	for _, entry := range entries {
		fields := strings.Split(entry, "\t")
		if len(fields) != 4 {
			return nil, fmt.Errorf("parse local branch %q", entry)
		}
		if fields[0] == name {
			branch = &model.Branch{Name: fields[0], SHA: fields[1], Current: fields[0] == current, Upstream: fields[2], DivergenceState: "not_tracked"}
			upstreamRef = fields[3]
			break
		}
	}
	if branch == nil {
		return nil, nil
	}
	l.populateDivergence(ctx, branch, upstreamRef)
	return branch, nil
}

func (l *BranchLister) inspectOrigin(ctx context.Context, name string) (*model.Branch, error) {
	output, err := l.run(ctx, "for-each-ref", "--format=%(refname:strip=3)\t%(objectname)", "refs/remotes/origin/"+name)
	if err != nil {
		return nil, fmt.Errorf("inspect origin branch: %w", err)
	}
	entries := lines(output)
	for _, entry := range entries {
		fields := strings.Split(entry, "\t")
		if len(fields) != 2 {
			return nil, fmt.Errorf("parse origin branch %q", entry)
		}
		if fields[0] == name {
			return &model.Branch{Name: fields[0], SHA: fields[1], DivergenceState: "not_applicable"}, nil
		}
	}
	return nil, nil
}

func (l *BranchLister) originURL(ctx context.Context) (string, bool, error) {
	output, err := l.run(ctx, "remote", "get-url", "origin")
	if err != nil {
		if isExitError(err) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("read origin URL: %w", err)
	}
	return strings.TrimSpace(output), true, nil
}

func (l *BranchLister) populateDivergence(ctx context.Context, branch *model.Branch, upstreamRef string) {
	if branch.Upstream == "" {
		return
	}
	branch.DivergenceState = "unavailable"
	if _, err := l.run(ctx, "show-ref", "--verify", "--quiet", upstreamRef); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			branch.DivergenceReason = "upstream_gone"
			branch.DivergenceMessage = fmt.Sprintf("configured upstream %s is absent from local refs", branch.Upstream)
		} else {
			branch.DivergenceMessage = fmt.Sprintf("inspect upstream %s: %v", branch.Upstream, err)
		}
		return
	}
	ahead, behind, err := l.divergence(ctx, "refs/heads/"+branch.Name, upstreamRef)
	if err != nil {
		branch.DivergenceMessage = err.Error()
		return
	}
	branch.DivergenceState = "available"
	branch.Ahead, branch.Behind = &ahead, &behind
}

func (l *BranchLister) divergence(ctx context.Context, branch, upstream string) (int, int, error) {
	output, err := l.run(ctx, "rev-list", "--left-right", "--count", branch+"..."+upstream)
	if err != nil {
		return 0, 0, fmt.Errorf("compare %s with %s: %w", strings.TrimPrefix(branch, "refs/heads/"), upstream, err)
	}
	fields := strings.Fields(output)
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("parse divergence for %s", branch)
	}
	ahead, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, 0, fmt.Errorf("parse ahead count for %s: %w", branch, err)
	}
	behind, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, 0, fmt.Errorf("parse behind count for %s: %w", branch, err)
	}
	return ahead, behind, nil
}

func (l *BranchLister) run(ctx context.Context, args ...string) (string, error) {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = l.workdir
	output, err := command.CombinedOutput()
	if err != nil {
		diagnostic := strings.TrimSpace(string(output))
		if diagnostic == "" {
			return "", err
		}
		return "", fmt.Errorf("%w: %s", err, diagnostic)
	}
	return string(output), nil
}

func sanitizeRemoteURL(remote string) string {
	parsed, err := url.Parse(remote)
	if err != nil || parsed.User == nil {
		return remote
	}
	parsed.User = nil
	return parsed.String()
}

func lines(output string) []string {
	trimmed := strings.TrimSuffix(output, "\n")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func isExitError(err error) bool {
	var exitError *exec.ExitError
	return errors.As(err, &exitError)
}
