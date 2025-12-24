package implementations

import (
	"context"
	"fmt"

	"github.com/revrost/go-openrouter"
)

type OpenRouterInference struct {
	client    *openrouter.Client
	modelName string
}

func NewOpenRouterInference(apiKey, appID, appReference, modelName string) *OpenRouterInference {
	return &OpenRouterInference{
		client:    openrouter.NewClient(apiKey, openrouter.WithXTitle(appID), openrouter.WithHTTPReferer(appReference)),
		modelName: modelName,
	}
}

func (oi *OpenRouterInference) GenerateText(ctx context.Context, prompt string) (string, int, error) {
	req := openrouter.ChatCompletionRequest{
		Model: oi.modelName,
		Messages: []openrouter.ChatCompletionMessage{
			openrouter.SystemMessage("You are a professional technical assistant who excels at accurately answering questions based on provided reference materials."),
			openrouter.UserMessage(prompt),
		},
		Temperature: 0.7,
		MaxTokens:   1000,
	}

	resp, err := oi.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", 0, err
	}
	if len(resp.Choices) == 0 {
		return "", 0, fmt.Errorf("no response from OpenRouter LLM")
	}

	return resp.Choices[0].Message.Content.Text, resp.Usage.TotalTokens, nil
}
