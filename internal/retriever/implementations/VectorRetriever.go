package implementations

import (
	"context"
	"fmt"

	embeddingBase "github.com/grandblue1/gorag/internal/embedding/base"
	vectordbBase "github.com/grandblue1/gorag/internal/vectordb/base"
	"github.com/grandblue1/gorag/pkg/models"
)

type VectorRetriever struct {
	db             vectordbBase.VectorDBService
	emb            embeddingBase.EmbeddingService
	scoreThreshold float32
}

// NewVectorRetriever creates a new VectorRetriever with the given VectorDBService.
func NewVectorRetriever(db vectordbBase.VectorDBService, emb embeddingBase.EmbeddingService, scoreThreshold float32) *VectorRetriever {
	return &VectorRetriever{
		db:             db,
		emb:            emb,
		scoreThreshold: scoreThreshold,
	}
}

// Retrieve retrieves the topK most similar vectors to the given query vector.
func (vr *VectorRetriever) Retrieve(ctx context.Context, query string, topK int) ([]models.SearchResult, error) {
	queryVector, err := vr.emb.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, err
	}
	return vr.db.Search(ctx, queryVector, topK, vr.scoreThreshold)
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
