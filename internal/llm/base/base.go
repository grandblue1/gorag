package base

import "context"

type InferenceService interface {
	GenerateText(ctx context.Context, prompt string) (response string, tokensUsed int, err error)
}
