package base

import (
	"context"

	"github.com/grandblue1/gorag/pkg/models"
)

type IndexerService interface {
	IndexDocument(ctx context.Context, docs []models.Document) error
	IndexDocumentsBatched(ctx context.Context, docs []models.Document) error
	Search(ctx context.Context, query string, topK int) ([]models.SearchResult, error)
	Close(ctx context.Context) error
}
