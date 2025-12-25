package factory

import (
	"github.com/grandblue1/gorag/internal/retriever/base"
	"github.com/grandblue1/gorag/internal/retriever/implementations"
)

// RetrieverCreator is a function type that creates a RetrieverService based on the provided Config.
type RetrieverCreator func(cfg Config) (base.RetrieverService, error)

// createNewVectorRetriever creates a new VectorRetriever instance.
func createNewVectorRetriever(cfg Config) (base.RetrieverService, error) {
	return implementations.NewVectorRetriever(cfg.vectordbService, cfg.embeddingService), nil
}

// createNewKeywordRetriever creates a new KeywordRetriever instance.
func createNewKeywordRetriever(cfg Config) (base.RetrieverService, error) {
	return implementations.NewKeywordRetriever(cfg.dbService), nil
}

// createNewHybridRetriever creates a new HybridRetriever instance.
func createNewHybridRetriever(cfg Config) (base.RetrieverService, error) {
	vectorRetriever := implementations.NewVectorRetriever(cfg.vectordbService, cfg.embeddingService)
	keywordRetriever := implementations.NewKeywordRetriever(cfg.dbService)

	return implementations.NewHybridRetriever(vectorRetriever, keywordRetriever, cfg.K), nil
}
