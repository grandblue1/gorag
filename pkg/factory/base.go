package factory

import (
	"fmt"
	"sync"
)

type Creator[S any, C any] func(config C) (S, error)

type Factory[S any, C any] struct {
	creators map[string]Creator[S, C]
	mu       sync.RWMutex
	name     string
}

func NewFactory[S any, C any](name string) *Factory[S, C] {
	return &Factory[S, C]{
		creators: make(map[string]Creator[S, C]),
		name:     name,
	}
}

func (f *Factory[S, C]) Register(serviceType string, creator Creator[S, C]) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.creators[serviceType] = creator
}

func (f *Factory[S, C]) UnRegister(serviceType string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.creators, serviceType)
}

func (f *Factory[S, C]) Create(serviceType string, config C) (S, error) {
	f.mu.RLock()
	creator, exists := f.creators[serviceType]
	f.mu.RUnlock()

	var zero S
	if !exists {
		return zero, fmt.Errorf("[%s] factory service type %s does not exist", f.name, serviceType)
	}

	return creator(config)
}

func (f *Factory[S, C]) IsRegistered(serviceType string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	_, exists := f.creators[serviceType]
	return exists
}

func (f *Factory[S, C]) GetRegisteredTypes() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()

	types := make([]string, 0, len(f.creators))
	for serviceType := range f.creators {
		types = append(types, serviceType)
	}
	return types
}
