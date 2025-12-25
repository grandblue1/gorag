package implementations

import (
	"context"

	indexerBase "github.com/grandblue1/gorag/internal/indexer/base"
	"github.com/grandblue1/gorag/pkg/models"
)

type ElasticLoader struct {
	indexer indexerBase.IndexerService
}

func NewElasticLoader(indexer indexerBase.IndexerService) *ElasticLoader {
	return &ElasticLoader{
		indexer: indexer,
	}
}

func (el *ElasticLoader) IndexDocuments(ctx context.Context, docs []models.Document) error {
	return el.indexer.IndexDocumentsBatched(ctx, docs)
}

func (el *ElasticLoader) Close(ctx context.Context) error {
	return el.indexer.Close(ctx)
}
