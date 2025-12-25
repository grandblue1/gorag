package retriever

import (
	"context"

	"github.com/grandblue1/gorag/internal/vectordb/base"
	"github.com/grandblue1/gorag/pkg/models"
)

type VectorRetriever struct {
	db base.VectorDBInterface
}

// NewVectorRetriever creates a new VectorRetriever with the given VectorDBInterface.
func NewVectorRetriever(db base.VectorDBInterface) *VectorRetriever {
	return &VectorRetriever{db: db}
}

// Retrieve retrieves the topK most similar vectors to the given query vector.
func (vr *VectorRetriever) Retrieve(ctx context.Context, queryVector []float32, topK int) ([]models.SearchResult, error) {
	return vr.db.Search(ctx, queryVector, topK)
}

// Close closes the underlying vector database connection.
func (vr *VectorRetriever) Close() error {
	return vr.db.Close()
}
