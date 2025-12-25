package base

import (
	"context"

	"github.com/grandblue1/gorag/pkg/models"
)

type VectorDBService interface {
	UpsertDocuments(ctx context.Context, docs []models.Document) error
	Search(ctx context.Context, queryVector []float32, topK int, scoreThreshold float32) ([]models.SearchResult, error)
	Close() error
}
