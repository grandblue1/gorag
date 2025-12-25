package rag

import (
	"context"
	"fmt"
	"strings"

	embeddingBase "github.com/grandblue1/gorag/internal/embedding/base"
	llmBase "github.com/grandblue1/gorag/internal/llm/base"
	"github.com/grandblue1/gorag/internal/vectordb/implementations"
	"github.com/grandblue1/gorag/pkg/models"
)

type RAGPipeline struct {
	embeddingService embeddingBase.EmbeddingService
	inferenceService llmBase.InferenceService
	vectorDB         *implementations.QDrantClient
	topK             int
}

func NewRagPipeline(
	embService embeddingBase.EmbeddingService,
	infService llmBase.InferenceService,
	vdb *implementations.QDrantClient,
	topK int,
) *RAGPipeline {
	return &RAGPipeline{
		embeddingService: embService,
		inferenceService: infService,
		vectorDB:         vdb,
		topK:             topK,
	}
}

func (p *RAGPipeline) Query(ctx context.Context, question string) (*models.RAGResponse, error) {
	// 1. Vectorize the question
	queryVector, err := p.embeddingService.GenerateEmbedding(ctx, question)
	if err != nil {
		return nil, fmt.Errorf("embedding error: %w", err)
	}

	// 2. Retrieve relevant documents
	retrievedDocs, err := p.vectorDB.Search(ctx, queryVector, p.topK)
	if err != nil {
		return nil, fmt.Errorf("search error: %w", err)
	}

	if len(retrievedDocs) == 0 {
		return &models.RAGResponse{
			Answer:  "Sorry, I couldn't find any relevant information.",
			Sources: []models.SearchResult{},
		}, nil
	}

	// 3. Build context from retrieved documents
	context_ := p.buildContext(retrievedDocs)

	// 4. Build prompt and call LLM to generate answer
	prompt := p.buildPrompt(question, context_)
	answer, tokenUsed, err := p.inferenceService.GenerateText(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("LLM error: %w", err)
	}

	return &models.RAGResponse{
		Answer:    answer,
		Sources:   retrievedDocs,
		TokenUsed: tokenUsed,
	}, nil
}

func (p *RAGPipeline) buildContext(docs []models.SearchResult) string {
	var sb strings.Builder
	sb.WriteString("Here is the relevant reference information:\n\n")

	for i, doc := range docs {
		sb.WriteString(fmt.Sprintf("Source %d:\n%s\n\n", i+1, doc.Document.Content))
	}

	return sb.String()
}

func (p *RAGPipeline) buildPrompt(question, context string) string {
	return fmt.Sprintf(`You are a professional technical assistant. Please answer the user's question based on the following reference information.

	%s

	User Question: %s

	Please note:
	1. Answer only based on the reference information, do not fabricate content
	2. If the reference information is insufficient, please clearly state so
	3. Answers should be accurate, professional, and easy to understand
	4. You can cite reference information numbers

	Your answer:`, context, question)
}
