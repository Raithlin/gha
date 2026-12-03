package review

import (
	"context"
	"fmt"

	"github.com/raithlin/gha/pkg/model"
)

type completionProvider interface {
	PRCompletionReadiness(context.Context, model.PRCompletionTarget, string) []model.PRCompletionEvidence
	MergePR(context.Context, model.PRCompletionTarget) (string, error)
}

// CompletionReadiness reads policy signals through a completion-capable provider.
func (s *Service) CompletionReadiness(ctx context.Context, target model.PRCompletionTarget, base string) []model.PRCompletionEvidence {
	provider, ok := s.provider.(completionProvider)
	if !ok {
		return nil
	}
	return provider.PRCompletionReadiness(ctx, target, base)
}

// MergePR submits the reviewed revision through a completion-capable provider.
func (s *Service) MergePR(ctx context.Context, target model.PRCompletionTarget) (string, error) {
	provider, ok := s.provider.(completionProvider)
	if !ok {
		return "", fmt.Errorf("provider does not support SHA-conditioned merge")
	}
	return provider.MergePR(ctx, target)
}
