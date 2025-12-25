package factory

import (
	"fmt"

	"github.com/grandblue1/gorag/internal/retriever/base"
	"github.com/grandblue1/gorag/internal/retriever/implementations"
)

// createNewVectorRetriever creates a new VectorRetriever instance.
func createNewVectorRetriever(cfg Config) (base.RetrieverService, error) {
	if cfg.vectordbService == nil {
		return nil, fmt.Errorf("vectordbService is required for VectorRetriever")
	}
	if cfg.embeddingService == nil {
		return nil, fmt.Errorf("embeddingService is required for VectorRetriever")
	}
	return implementations.NewVectorRetriever(cfg.vectordbService, cfg.embeddingService, cfg.ScoreThreshold), nil
}

// createNewKeywordRetriever creates a new KeywordRetriever instance.
func createNewKeywordRetriever(cfg Config) (base.RetrieverService, error) {
	if cfg.indexerService == nil {
		return nil, fmt.Errorf("indexerService is required for KeywordRetriever")
	}
	return implementations.NewKeywordRetriever(cfg.indexerService), nil
}

// createNewHybridRetriever creates a new HybridRetriever instance.
func createNewHybridRetriever(cfg Config) (base.RetrieverService, error) {
	if cfg.vectordbService == nil {
		return nil, fmt.Errorf("vectordbService is required for HybridRetriever")
	}
	if cfg.embeddingService == nil {
		return nil, fmt.Errorf("embeddingService is required for HybridRetriever")
	}
	if cfg.indexerService == nil {
		return nil, fmt.Errorf("indexerService is required for HybridRetriever")
	}

	vectorRetriever := implementations.NewVectorRetriever(cfg.vectordbService, cfg.embeddingService, cfg.ScoreThreshold)
	keywordRetriever := implementations.NewKeywordRetriever(cfg.indexerService)

	return implementations.NewHybridRetriever(vectorRetriever, keywordRetriever, cfg.K), nil
}
