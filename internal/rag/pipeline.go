package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/grandblue1/gorag/internal/embedding"
	"github.com/grandblue1/gorag/internal/vectordb"
	"github.com/grandblue1/gorag/pkg/models"
	"github.com/sashabaranov/go-openai"
)

type RAGPipeline struct {
	embeddingService embedding.EmbeddingService
	vectorDB         *vectordb.QDrantClient
	llmClient        *openai.Client
	topK             int
}

func NewRagPipeline(
	embService embedding.EmbeddingService,
	vdb *vectordb.QDrantClient,
	openaiKey string,
	topK int,
) *RAGPipeline {
	return &RAGPipeline{
		embeddingService: embService,
		vectorDB:         vdb,
		llmClient:        openai.NewClient(openaiKey),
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

	// 3. Generate answer using LLM
	context_ := p.buildContext(retrievedDocs)

	// 4. Call LLM to generate answer
	answer, tokenUsed, err := p.generateAnswer(ctx, question, context_)
	if err != nil {
		return nil, fmt.Errorf("LLM error: %w", err)
	}

	return &models.RAGResponse{
		Answer:    answer,
		Sources:   retrievedDocs,
		TokenUsed: tokenUsed,
	}, nil
}

// buildContext builds context prompt
func (p *RAGPipeline) buildContext(docs []models.SearchResult) string {
	var sb strings.Builder
	sb.WriteString("Here is the relevant reference information:\n\n")

	for i, doc := range docs {
		sb.WriteString(fmt.Sprintf("Source %d:\n%s\n\n", i+1, doc.Document.Content))
	}

	return sb.String()
}

// generateAnswer calls LLM to generate final answer
func (p *RAGPipeline) generateAnswer(ctx context.Context, question, context string) (string, int, error) {
	prompt := fmt.Sprintf(`You are a professional technical assistant. Please answer the user's question based on the following reference information.
	
	%s
	
	User Question: %s
	
	Please note:
	1. Answer only based on the reference information, do not fabricate content
	2. If the reference information is insufficient, please clearly state so
	3. Answers should be accurate, professional, and easy to understand
	4. You can cite reference information numbers
	
	Your answer:`, context, question)

	req := openai.ChatCompletionRequest{
		Model: openai.GPT3Dot5Turbo,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: "You are a professional technical assistant who excels at accurately answering questions based on provided reference materials.",
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: prompt,
			},
		},
		Temperature:         0.7,
		MaxCompletionTokens: 1000,
	}

	resp, err := p.llmClient.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", 0, err
	}
	if len(resp.Choices) == 0 {
		return "", 0, fmt.Errorf("no response from LLM")
	}

	return resp.Choices[0].Message.Content, resp.Usage.TotalTokens, nil
}
