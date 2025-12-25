package factory

import (
	"fmt"

	"github.com/grandblue1/gorag/internal/llm/base"
	"github.com/grandblue1/gorag/internal/llm/implementations"
)

// createOpenAIInference creates an OpenAI inference service
func createOpenAIInference(config Config) (base.InferenceService, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("APIKey is required for OpenAI inference service")
	}
	if config.ModelName == "" {
		return nil, fmt.Errorf("ModelName is required for OpenAI inference service")
	}

	service := implementations.NewOpenAIInference(config.APIKey, config.ModelName)
	return service, nil
}

// createOpenRouterInference creates an OpenRouter inference service
func createOpenRouterInference(config Config) (base.InferenceService, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("APIKey is required for OpenRouter inference service")
	}
	if config.ModelName == "" {
		return nil, fmt.Errorf("ModelName is required for OpenRouter inference service")
	}

	service := implementations.NewOpenRouterInference(
		config.APIKey,
		config.AppID,
		config.AppReference,
		config.ModelName,
	)
	return service, nil
}

// createOllamaInference creates an Ollama inference service
func createOllamaInference(config Config) (base.InferenceService, error) {
	if config.Host == "" {
		return nil, fmt.Errorf("Host is required for Ollama inference service")
	}
	if config.ModelName == "" {
		return nil, fmt.Errorf("ModelName is required for Ollama inference service")
	}

	service := implementations.NewOllamaInference(
		config.Host,
		config.ModelName,
	)
	return service, nil
}
