package implementations

import (
	"context"

	vectordb "github.com/grandblue1/gorag/internal/vectordb/base"
	"github.com/grandblue1/gorag/pkg/models"
)

type QdrantLoader struct {
	vectordbService vectordb.VectorDBService
}

func NewQdrantLoader(vectordb vectordb.VectorDBService) *QdrantLoader {
	return &QdrantLoader{
		vectordbService: vectordb,
	}
}

func (ql *QdrantLoader) IndexDocuments(ctx context.Context, docs []models.Document) error {
	return ql.vectordbService.UpsertDocuments(ctx, docs)
}
