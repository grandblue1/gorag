package implementations

import (
	"context"

	indexerBase "github.com/grandblue1/gorag/internal/indexer/base"
	"github.com/grandblue1/gorag/pkg/models"
)

type KeywordRetriever struct {
	indexer indexerBase.IndexerService
}

func NewKeywordRetriever(indexer indexerBase.IndexerService) *KeywordRetriever {
	return &KeywordRetriever{indexer: indexer}
}

// Retrieve retrieves the topK most relevant documents to the given query.
func (kr *KeywordRetriever) Retrieve(ctx context.Context, query string, topK int) ([]models.SearchResult, error) {
	return kr.indexer.Search(ctx, query, topK)
}
