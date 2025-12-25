package implementations

import (
	"context"
	"fmt"
	"sort"

	"github.com/grandblue1/gorag/pkg/models"
)

type HybridRetriever struct {
	VectorRetriever  *VectorRetriever
	KeywordRetriever *KeywordRetriever
	K                float64 // RRF parameter
}

func NewHybridRetriever(vr *VectorRetriever, kr *KeywordRetriever, k float64) *HybridRetriever {
	return &HybridRetriever{
		VectorRetriever:  vr,
		KeywordRetriever: kr,
		K:                k,
	}
}

func (hr *HybridRetriever) Retrieve(ctx context.Context, query string, topK int) ([]models.SearchResult, error) {

	semanticDocs, err := hr.VectorRetriever.Retrieve(ctx, query, topK)
	if err != nil {
		return nil, fmt.Errorf("[HybridRetriever] retrieve error: %w", err)
	}

	keywordDocs, err := hr.KeywordRetriever.Retrieve(ctx, query, topK)
	if err != nil {
		return nil, fmt.Errorf("[HybridRetriever] retrieve error: %w", err)
	}

	// Apply RRF fusion
	scores := make(map[string]float64)

	// Semantic ranks (1-based)
	for i, doc := range semanticDocs {
		rank := float64(i + 1)
		scores[doc.Document.ID] += 1.0 / (rank + hr.K) // k=60 standard
	}

	// Keyword ranks
	for i, doc := range keywordDocs {
		rank := float64(i + 1)
		scores[doc.Document.ID] += 1.0 / (rank + hr.K)
	}

	// Sort by RRF score, return top-K

	// Create a map to get documents by ID
	docMap := make(map[string]models.Document)
	for _, doc := range append(semanticDocs, keywordDocs...) {
		if _, ok := docMap[doc.Document.ID]; !ok {
			docMap[doc.Document.ID] = doc.Document
		}
	}

	// Create results slice
	results := make([]models.SearchResult, 0, len(scores))
	for docId, score := range scores {
		results = append(results, models.SearchResult{
			Document: docMap[docId],
			Score:    score,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if topK > 0 && len(results) > topK {
		results = results[:topK]
	}

	return results, nil
}

func (hr *HybridRetriever) Close(ctx context.Context) error {
	err := hr.VectorRetriever.Close(ctx)
	if err != nil {
		return fmt.Errorf("[HybridRetriever] error close vector retriever: %w", err)
	}

	err = hr.KeywordRetriever.Close(ctx)
	if err != nil {
		return fmt.Errorf("[HybridRetriever] error close keyword retriever: %w", err)
	}

	return nil
}
