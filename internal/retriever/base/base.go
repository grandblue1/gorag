package base

import (
	"context"

	"github.com/grandblue1/gorag/pkg/models"
)

type RetrieverService interface {
	Retrieve(ctx context.Context, queryString string, topK int) ([]models.SearchResult, error)
	Close(ctx context.Context) error
}
