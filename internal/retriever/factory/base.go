package factory

import (
	"fmt"
	"sync"

	db "github.com/grandblue1/gorag/internal/db"
	embedding "github.com/grandblue1/gorag/internal/embedding/base"
	base "github.com/grandblue1/gorag/internal/retriever/base"
	vectordb "github.com/grandblue1/gorag/internal/vectordb/base"
)

type Config struct {
	ServiceType string

	embeddingService embedding.EmbeddingService
	vectordbService  vectordb.VectorDBInterface

	dbService *db.ElasticSearchDB

	K float64 // RRF parameter
}

type FactoryInterface interface {
	Create(config Config) (base.RetrieverService, error)
	Register(serviceType string, creator RetrieverCreator)
	UnRegister(serviceType string)
	IsRegistered(serviceType string) bool
	GetRegisteredTypes() []string
	registerDefaults()
}

type Factory struct {
	creators map[string]RetrieverCreator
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
		creators: make(map[string]RetrieverCreator),
	}
}

func (f *Factory) Register(serviceType string, creator RetrieverCreator) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.creators[serviceType] = creator
}

func (f *Factory) UnRegister(serviceType string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	delete(f.creators, serviceType)
}

func (f *Factory) Create(config Config) (base.RetrieverService, error) {
	f.mu.Lock()
	creator, exists := f.creators[config.ServiceType]
	f.mu.Unlock()
	if !exists {
		return nil, fmt.Errorf("[RetrieverFactory] factory service type %s does not exist", config.ServiceType)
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
	f.Register("vector", createNewVectorRetriever)
	f.Register("keyword", createNewKeywordRetriever)
	f.Register("hybrid", createNewHybridRetriever)
}
