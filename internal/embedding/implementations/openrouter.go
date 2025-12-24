package implementations

import (
	"context"
	"fmt"

	"github.com/revrost/go-openrouter"
)

type OpenRouterEmbeddings struct {
	client    *openrouter.Client
	modelName string
}

func NewOpenRouterEmbeddings(apiKey, appID, appReference, modelName string) *OpenRouterEmbeddings {
	return &OpenRouterEmbeddings{
		client:    openrouter.NewClient(apiKey, openrouter.WithXTitle(appID), openrouter.WithHTTPReferer(appReference)),
		modelName: modelName,
	}
}

func (es *OpenRouterEmbeddings) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	req := openrouter.EmbeddingsRequest{
		Model: es.modelName,
		Input: []string{text},
	}

	resp, err := es.client.CreateEmbeddings(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("OpenRouter embedding generation failed: %v", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("OpenRouter no embeddings returned")
	}

	return float64To32(resp.Data[0].Embedding.Vector), nil
}

func (es *OpenRouterEmbeddings) BatchGenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	const batchSize = 100
	var allEmbeddings [][]float32

	for i := 0; i < len(texts); i += batchSize {
		end := i + batchSize
		if end > len(texts) {
			end = len(texts)
		}

		batchTexts := texts[i:end]

		req := openrouter.EmbeddingsRequest{
			Input: batchTexts,
			Model: es.modelName,
		}
		resp, err := es.client.CreateEmbeddings(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("OpenRouter failed to generate embeddings: %v", err)
		}

		for _, data := range resp.Data {
			allEmbeddings = append(allEmbeddings, float64To32(data.Embedding.Vector))
		}
	}

	return allEmbeddings, nil
}

func float64To32(src []float64) []float32 {
	out := make([]float32, len(src))
	for i, v := range src {
		out[i] = float32(v)
	}
	return out
}

func (es *OpenRouterEmbeddings) Close() error {
	// No resources to clean up for OpenRouter client
	return nil
}
