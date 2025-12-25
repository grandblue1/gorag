package implementations

import (
	"context"
	"fmt"

	"github.com/grandblue1/gorag/internal/db"
	"github.com/grandblue1/gorag/pkg/models"
)

type KeywordRetriever struct {
	client db.ElasticSearchDB
}

// NewKeywordRetriever creates a new KeywordRetriever with the given ElasticSearchDB client.
func NewKeywordRetriever(client db.ElasticSearchDB) *KeywordRetriever {
	return &KeywordRetriever{client: client}
}

// Retrieve retrieves the topK most relevant documents to the given query.
func (kr *KeywordRetriever) Retrieve(ctx context.Context, query string, topK int) ([]models.SearchResult, error) {
	return kr.client.Search(ctx, query, topK)
}

// Close closes the underlying ElasticSearchDB connection.
func (kr *KeywordRetriever) Close(ctx context.Context) error {
	err := kr.client.Close(ctx)
	if err != nil {
		return fmt.Errorf("[KeywordRetriever] error close ElasticSearch client: %w", err)
	}

	return nil
}
