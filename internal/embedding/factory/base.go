package factory

import (
	"fmt"
	"sync"

	"github.com/grandblue1/gorag/internal/embedding/base"
)

type FactoryInterface interface {
	Create(config Config) (base.EmbeddingService, error)
	Register(serviceType string, creator EmbeddingCreator)
	UnRegister(serviceType string)
	IsRegistered(serviceType string) bool
	registerDefaults()
}

type Factory struct {
	creators map[string]EmbeddingCreator
	mu       sync.RWMutex
}

var (
	globalFactory FactoryInterface
	once          sync.Once
)

func GetFactory() FactoryInterface {
	once.Do(func() {
		globalFactory = NewFactory()
		globalFactory.registerDefaults() // Register default implementations
	})

	return globalFactory
}

func NewFactory() FactoryInterface {
	return &Factory{
		creators: make(map[string]EmbeddingCreator),
	}
}

func (f *Factory) Register(serviceType string, creator EmbeddingCreator) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.creators[serviceType] = creator
}

func (f *Factory) UnRegister(serviceType string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	delete(f.creators, serviceType)
}

func (f *Factory) Create(config Config) (base.EmbeddingService, error) {
	f.mu.Lock()
	creator, exists := f.creators[config.ServiceType]
	f.mu.Unlock()
	if !exists {
		return nil, fmt.Errorf("[EmbeddingFactory] factory service type %s does not exist", config.ServiceType)
	}

	return creator(config)
}

func (f *Factory) IsRegistered(serviceType string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	_, exists := f.creators[serviceType]

	return exists
}

func (f *Factory) GetRegisteredTypes() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()

	types := make([]string, 0, len(f.creators))
	for creator := range f.creators {
		types = append(types, creator)
	}

	return types
}

func (f *Factory) registerDefaults() {
	f.Register("openai", createOpenAIEmbedding)
	f.Register("openrouter", createOpenRouterEmbedding)
	f.Register("onnx", createOnnxEmbedding)
}
