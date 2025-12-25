package base

import (
	"context"

	"github.com/grandblue1/gorag/pkg/models"
)

type AugmenterService interface {
	BuildPrompt(ctx context.Context, question string, docs []models.SearchResult) (string, error)
}
