package implementations

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

type OpenAIInference struct {
	client    *openai.Client
	modelName string
}

func NewOpenAIInference(apiKey, modelName string) *OpenAIInference {
	return &OpenAIInference{
		client:    openai.NewClient(apiKey),
		modelName: modelName,
	}
}

func (oa *OpenAIInference) GenerateText(ctx context.Context, prompt string) (string, int, error) {
	req := openai.ChatCompletionRequest{
		Model: oa.modelName,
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

	resp, err := oa.client.CreateChatCompletion(ctx, req)

	if err != nil {
		return "", 0, err
	}
	if len(resp.Choices) == 0 {
		return "", 0, fmt.Errorf("no response from OpenAI LLM")
	}

	return resp.Choices[0].Message.Content, resp.Usage.TotalTokens, nil
}
