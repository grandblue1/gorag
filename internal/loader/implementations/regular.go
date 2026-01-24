package implementations

import (
	"context"

	"github.com/grandblue1/gorag/pkg/models"
)

type RegularLoader struct {
	elasticLoader *ElasticLoader
	qdrantLoader  *QdrantLoader
}

func NewRegularLoader(elasticLoader *ElasticLoader, qdrantLoader *QdrantLoader) *RegularLoader {
	return &RegularLoader{
		elasticLoader: elasticLoader,
		qdrantLoader:  qdrantLoader,
	}
}

func (rl *RegularLoader) IndexDocuments(ctx context.Context, docs []models.Document) error {
	if err := rl.qdrantLoader.IndexDocuments(ctx, docs); err != nil {
		return err
	}

	return rl.elasticLoader.IndexDocuments(ctx, docs)
}
