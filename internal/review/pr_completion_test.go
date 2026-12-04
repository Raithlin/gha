package review

import (
	"context"
	"testing"

	"github.com/raithlin/gha/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeCompletionProvider struct {
	fakeProvider
	target model.PRCompletionTarget
	base   string
}

func (p *fakeCompletionProvider) PRCompletionReadiness(_ context.Context, target model.PRCompletionTarget, base string) []model.PRCompletionEvidence {
	p.target, p.base = target, base
	return []model.PRCompletionEvidence{{Input: "readiness", State: "ready"}}
}

func (p *fakeCompletionProvider) MergePR(_ context.Context, target model.PRCompletionTarget) (string, error) {
	p.target = target
	return "merged", nil
}

func TestCompletionProviderDispatch(t *testing.T) {
	ctx := context.Background()
	target := model.PRCompletionTarget{Number: 42, HeadSHA: "reviewed", Method: "squash"}
	unsupported := NewService(&fakeProvider{})
	assert.Nil(t, unsupported.CompletionReadiness(ctx, target, "main"))
	_, err := unsupported.MergePR(ctx, target)
	require.ErrorContains(t, err, "does not support SHA-conditioned merge")

	provider := &fakeCompletionProvider{}
	service := NewService(provider)
	assert.Equal(t, []model.PRCompletionEvidence{{Input: "readiness", State: "ready"}}, service.CompletionReadiness(ctx, target, "main"))
	assert.Equal(t, target, provider.target)
	assert.Equal(t, "main", provider.base)
	updated := target
	updated.HeadSHA = "another-revision"
	commit, err := service.MergePR(ctx, updated)
	require.NoError(t, err)
	assert.Equal(t, "merged", commit)
	assert.Equal(t, updated, provider.target)
}
