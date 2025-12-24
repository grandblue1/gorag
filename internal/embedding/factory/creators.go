package factory

import (
	"fmt"

	"github.com/grandblue1/gorag/internal/embedding/base"
	"github.com/grandblue1/gorag/internal/embedding/implementations"
)

type EmbeddingCreator func(config Config) (base.EmbeddingService, error)

// createOpenAIEmbedding creates an OpenAI embedding service
func createOpenAIEmbedding(config Config) (base.EmbeddingService, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("APIKey is required for OpenAI embedding service")
	}

	return implementations.NewOpenAIEmbeddings(config.APIKey), nil
}

// createOpenRouterEmbedding creates an OpenRouter embedding service
func createOpenRouterEmbedding(config Config) (base.EmbeddingService, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("APIKey is required for OpenRouter embedding service")
	}
	if config.ModelName == "" {
		return nil, fmt.Errorf("ModelName is required for OpenRouter embedding service")
	}

	return implementations.NewOpenRouterEmbeddings(
		config.APIKey,
		config.AppID,
		config.AppReference,
		config.ModelName,
	), nil
}

// createOnnxEmbedding creates an ONNX embedding service
func createOnnxEmbedding(config Config) (base.EmbeddingService, error) {
	if config.ModelPath == "" {
		return nil, fmt.Errorf("ModelPath is required for ONNX embedding service")
	}
	if config.TokenizerPath == "" {
		return nil, fmt.Errorf("TokenizerPath is required for ONNX embedding service")
	}
	if config.PoolSize <= 0 {
		config.PoolSize = 1 // default pool size
	}

	return implementations.NewOnnxEmbeddings(
		config.ModelPath,
		config.TokenizerPath,
		config.PoolSize,
	)
}
