package factory

import (
	"fmt"
	"sync"

	"github.com/grandblue1/gorag/internal/vectordb/base"
)

type Config struct {
	ServiceType    string
	Address        string
	CollectionName string
}

type FactoryInterface interface {
	Create(config Config) (base.VectorDBInterface, error)
	Register(serviceType string, creator VectorDBCreator)
	UnRegister(serviceType string)
	IsRegistered(serviceType string) bool
	registerDefaults()
}

type Factory struct {
	creators map[string]VectorDBCreator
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
		creators: make(map[string]VectorDBCreator),
	}
}

func (f *Factory) Create(config Config) (base.VectorDBInterface, error) {
	f.mu.Lock()
	creator, exists := f.creators[config.ServiceType]
	f.mu.Unlock()
	if !exists {
		return nil, fmt.Errorf("[VectorDB] factory  service type %s does not exist", config.ServiceType)
	}

	return creator(config)
}

func (f *Factory) Register(serviceType string, creator VectorDBCreator) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.creators[serviceType] = creator
}

func (f *Factory) UnRegister(serviceType string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	delete(f.creators, serviceType)
}

func (f *Factory) IsRegistered(serviceType string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	_, exists := f.creators[serviceType]
	return exists
}

func (f *Factory) registerDefaults() {
	f.Register("qdrant", createQDrantVectorDB)
}
