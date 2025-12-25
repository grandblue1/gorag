package factory

import (
	"sync"

	"github.com/grandblue1/gorag/internal/embedding/base"
	baseFactory "github.com/grandblue1/gorag/pkg/factory"
)

type EmbeddingFactory struct {
	*baseFactory.Factory[base.EmbeddingService, Config]
}

var (
	globalFactory *EmbeddingFactory
	once          sync.Once
)

func GetFactory() *EmbeddingFactory {
	once.Do(func() {
		globalFactory = &EmbeddingFactory{
			Factory: baseFactory.NewFactory[base.EmbeddingService, Config]("EmbeddingFactory"),
		}
		globalFactory.registerDefaults()
	})

	return globalFactory
}

func (f *EmbeddingFactory) Create(config Config) (base.EmbeddingService, error) {
	return f.Factory.Create(config.ServiceType, config)
}

func (f *EmbeddingFactory) registerDefaults() {
	f.Register("openai", createOpenAIEmbedding)
	f.Register("openrouter", createOpenRouterEmbedding)
	f.Register("onnx", createOnnxEmbedding)
}
