package factory

import (
	"fmt"
	"sync"

	"github.com/grandblue1/gorag/internal/llm/base"
)

// Config holds the configuration for creating an LLM Inference service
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

// FactoryInterface defines the interface for the LLM Inference factory
type FactoryInterface interface {
	Create(config Config) (base.InferenceService, error)
	Register(serviceType string, creator InferenceCreator)
	UnRegister(serviceType string)
	IsRegistered(serviceType string) bool
	registerDefaults()
}

// Factory is the concrete implementation of FactoryInterface
type Factory struct {
	creators map[string]InferenceCreator
	mu       sync.RWMutex
}

var (
	globalFactory FactoryInterface
	once          sync.Once
)

// GetFactory returns the singleton instance of the Factory
func GetFactory() FactoryInterface {
	once.Do(func() {
		globalFactory = NewFactory()
		globalFactory.registerDefaults() // Register default implementations
	})

	return globalFactory
}

// NewFactory creates a new instance of Factory
func NewFactory() FactoryInterface {
	return &Factory{
		creators: make(map[string]InferenceCreator),
	}
}

// Register adds a new InferenceCreator to the factory
func (f *Factory) Register(serviceType string, creator InferenceCreator) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.creators[serviceType] = creator
}

// UnRegister removes an InferenceCreator from the factory
func (f *Factory) UnRegister(serviceType string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	delete(f.creators, serviceType)
}

// Create creates an InferenceService based on the provided Config
func (f *Factory) Create(config Config) (base.InferenceService, error) {
	f.mu.Lock()
	creator, exists := f.creators[config.ServiceType]
	f.mu.Unlock()
	if !exists {
		return nil, fmt.Errorf("[llmFactory] factory service type %s does not exist", config.ServiceType)
	}

	return creator(config)
}

// IsRegistered checks if a service type is registered in the factory
func (f *Factory) IsRegistered(serviceType string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	_, exists := f.creators[serviceType]
	return exists
}

// registerDefaults registers the default LLM Inference implementations
func (f *Factory) registerDefaults() {
	f.Register("openai", createOpenAIInference)
	f.Register("openrouter", createOpenRouterInference)
	f.Register("ollama", createOllamaInference)
}
