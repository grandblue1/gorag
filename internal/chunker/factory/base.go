package factory

import (
	"sync"

	"github.com/grandblue1/gorag/internal/chunker/base"
	baseFactory "github.com/grandblue1/gorag/pkg/factory"
)

type Config struct {
	ServiceType  string
	ChunkSize    int // Characters per chunk
	ChunkOverlap int // Overlap characters
}

type ChunkerFactory struct {
	*baseFactory.Factory[base.ChunkerService, Config]
}

var (
	globalFactory *ChunkerFactory
	once          sync.Once
)

func GetFactory() *ChunkerFactory {
	once.Do(func() {
		globalFactory = &ChunkerFactory{
			Factory: baseFactory.NewFactory[base.ChunkerService, Config]("ChunkerFactory"),
		}
		globalFactory.registerDefaults()
	})

	return globalFactory
}

func (f *ChunkerFactory) Create(config Config) (base.ChunkerService, error) {
	return f.Factory.Create(config.ServiceType, config)
}

func (f *ChunkerFactory) registerDefaults() {
	f.Register("text_splitter", createTextSplitter)
}
