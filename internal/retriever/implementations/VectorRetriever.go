package implementations

import (
	"context"
	"fmt"

	embeddingBase "github.com/grandblue1/gorag/internal/embedding/base"
	vectordbBase "github.com/grandblue1/gorag/internal/vectordb/base"
	"github.com/grandblue1/gorag/pkg/models"
)

type VectorRetriever struct {
	db  vectordbBase.VectorDBInterface
	emb embeddingBase.EmbeddingService
}

// NewVectorRetriever creates a new VectorRetriever with the given VectorDBInterface.
func NewVectorRetriever(db vectordbBase.VectorDBInterface, emb embeddingBase.EmbeddingService) *VectorRetriever {
	return &VectorRetriever{db: db, emb: emb}
}

// Retrieve retrieves the topK most similar vectors to the given query vector.
func (vr *VectorRetriever) Retrieve(ctx context.Context, query string, topK int) ([]models.SearchResult, error) {
	queryVector, err := vr.emb.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, err
	}
	return vr.db.Search(ctx, queryVector, topK)
}

// Close closes the underlying vector database connection.
func (vr *VectorRetriever) Close(ctx context.Context) error {
	err := vr.db.Close()
	if err != nil {
		return fmt.Errorf("[VectorRetriever] error close vector db: %w", err)
	}
	err = vr.emb.Close()
	if err != nil {
		return fmt.Errorf("[VectorRetriever] error close embedding service: %w", err)
	}

	return nil
}
