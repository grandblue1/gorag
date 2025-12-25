package rag

import (
	"context"
	"fmt"

	augmenterBase "github.com/grandblue1/gorag/internal/augmenter/base"
	llmBase "github.com/grandblue1/gorag/internal/llm/base"
	retrieverBase "github.com/grandblue1/gorag/internal/retriever/base"
	"github.com/grandblue1/gorag/pkg/models"
)

type RAGPipeline struct {
	retriever retrieverBase.RetrieverService
	augmenter augmenterBase.AugmenterService
	generator llmBase.InferenceService
	topK      int
}

func NewRagPipeline(
	retrieverService retrieverBase.RetrieverService,
	augmenterService augmenterBase.AugmenterService,
	generatorService llmBase.InferenceService,
	topK int,
) *RAGPipeline {
	return &RAGPipeline{
		retriever: retrieverService,
		augmenter: augmenterService,
		generator: generatorService,
		topK:      topK,
	}
}

func (p *RAGPipeline) Query(ctx context.Context, question string) (*models.RAGResponse, error) {
	// Phase 1: Retrieve relevant documents
	retrievedDocs, err := p.retriever.Retrieve(ctx, question, p.topK)
	if err != nil {
		return nil, fmt.Errorf("retrieval error: %w", err)
	}

	if len(retrievedDocs) == 0 {
		return &models.RAGResponse{
			Answer:  "Sorry, I couldn't find any relevant information.",
			Sources: []models.SearchResult{},
		}, nil
	}

	// Phase 2: Augment - Build prompt with retrieved context
	prompt, err := p.augmenter.BuildPrompt(ctx, question, retrievedDocs)
	if err != nil {
		return nil, fmt.Errorf("augmentation error: %w", err)
	}

	// Phase 3: Generate answer using LLM
	answer, tokenUsed, err := p.generator.GenerateText(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("generation error: %w", err)
	}

	return &models.RAGResponse{
		Answer:    answer,
		Sources:   retrievedDocs,
		TokenUsed: tokenUsed,
	}, nil
}

func (p *RAGPipeline) Close(ctx context.Context) error {
	if err := p.retriever.Close(ctx); err != nil {
		return fmt.Errorf("failed to close retriever: %w", err)
	}
	return nil
}
