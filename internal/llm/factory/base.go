package factory

import (
	"sync"

	"github.com/grandblue1/gorag/internal/llm/base"
	baseFactory "github.com/grandblue1/gorag/pkg/factory"
)

type Config struct {
	ServiceType string

	APIKey    string
	ModelName string

	// OpenRouter specific
	AppID        string
	AppReference string

	// Ollama specific
	Host string
}

type LLMFactory struct {
	*baseFactory.Factory[base.InferenceService, Config]
}

var (
	globalFactory *LLMFactory
	once          sync.Once
)

func GetFactory() *LLMFactory {
	once.Do(func() {
		globalFactory = &LLMFactory{
			Factory: baseFactory.NewFactory[base.InferenceService, Config]("LLMFactory"),
		}
		globalFactory.registerDefaults()
	})

	return globalFactory
}

func (f *LLMFactory) Create(config Config) (base.InferenceService, error) {
	return f.Factory.Create(config.ServiceType, config)
}

func (f *LLMFactory) registerDefaults() {
	f.Register("openai", createOpenAIInference)
	f.Register("openrouter", createOpenRouterInference)
	f.Register("ollama", createOllamaInference)
}
