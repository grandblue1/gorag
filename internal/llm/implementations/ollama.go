package implementations

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ollama/ollama/api"
)

type OllamaInference struct {
	client    *api.Client
	modelName string
}

func NewOllamaInference(host, modelName string) *OllamaInference {
	client := api.NewClient(
		&url.URL{
			Scheme: "http",
			Host:   host,
		},
		&http.Client{},
	)
	return &OllamaInference{
		client:    client,
		modelName: modelName,
	}
}

func (o *OllamaInference) GenerateText(ctx context.Context, prompt string) (string, int, error) {
	messages := []api.Message{
		{
			Role:    "system",
			Content: "You are a professional technical assistant who excels at accurately answering questions based on provided reference materials.",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}
	req := &api.ChatRequest{
		Model:    o.modelName,
		Messages: messages,
	}

	var fullResponse string
	var totalTokens int

	err := o.client.Chat(ctx, req, func(response api.ChatResponse) error {
		fullResponse += response.Message.Content
		if response.Done {
			totalTokens = response.PromptEvalCount + response.EvalCount
		}
		return nil
	})

	if err != nil {
		return "", 0, fmt.Errorf("failed to get response from Ollama LLM: %w", err)
	}

	if fullResponse == "" {
		return "", 0, fmt.Errorf("empty response from Ollama LLM")
	}

	return fullResponse, totalTokens, nil
}
