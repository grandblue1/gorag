package implementations

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

type OpenAIEmbeddings struct {
	client *openai.Client
	model  openai.EmbeddingModel
}

func NewOpenAIEmbeddings(apiKey string) *OpenAIEmbeddings {
	return &OpenAIEmbeddings{
		client: openai.NewClient(apiKey),
		model:  openai.SmallEmbedding3,
	}
}

// GenerateEmbedding generates embedding for a single text
func (es *OpenAIEmbeddings) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	req := openai.EmbeddingRequest{
		Input: text,
		Model: es.model,
	}

	resp, err := es.client.CreateEmbeddings(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %v", err)
	}

	return resp.Data[0].Embedding, nil
}

// BatchGenerateEmbeddings generates embeddings in batch (performance optimization)
func (s *OpenAIEmbeddings) BatchGenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	// OpenAI supports up to 2048 inputs per request
	const batchSize = 100
	var allEmbeddings [][]float32

	for i := 0; i < len(texts); i += batchSize {
		end := i + batchSize
		if end > len(texts) {
			end = len(texts)
		}

		batchTexts := texts[i:end]

		req := openai.EmbeddingRequest{
			Input: batchTexts,
			Model: s.model,
		}
		resp, err := s.client.CreateEmbeddings(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to generate embeddings: %v", err)
		}

		for _, data := range resp.Data {
			allEmbeddings = append(allEmbeddings, data.Embedding)
		}
	}

	return allEmbeddings, nil
}

func (s *OpenAIEmbeddings) Close() error {
	// No resources to clean up for OpenAI client
	return nil
}
