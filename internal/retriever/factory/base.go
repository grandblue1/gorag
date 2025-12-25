package factory

import (
	"sync"

	embedding "github.com/grandblue1/gorag/internal/embedding/base"
	indexer "github.com/grandblue1/gorag/internal/indexer/base"
	"github.com/grandblue1/gorag/internal/retriever/base"
	vectordb "github.com/grandblue1/gorag/internal/vectordb/base"
	baseFactory "github.com/grandblue1/gorag/pkg/factory"
)

type Config struct {
	ServiceType string

	embeddingService embedding.EmbeddingService
	vectordbService  vectordb.VectorDBService

	indexerService indexer.IndexerService

	K              float64 // RRF parameter for hybrid retriever
	ScoreThreshold float32 // Minimum similarity score threshold for vector search
}

type RetrieverFactory struct {
	*baseFactory.Factory[base.RetrieverService, Config]
}

var (
	globalFactory *RetrieverFactory
	once          sync.Once
)

func GetFactory() *RetrieverFactory {
	once.Do(func() {
		globalFactory = &RetrieverFactory{
			Factory: baseFactory.NewFactory[base.RetrieverService, Config]("RetrieverFactory"),
		}
		globalFactory.registerDefaults()
	})

	return globalFactory
}
func (f *RetrieverFactory) Create(config Config) (base.RetrieverService, error) {
	return f.Factory.Create(config.ServiceType, config)
}
func (f *RetrieverFactory) registerDefaults() {
	f.Register("vector", createNewVectorRetriever)
	f.Register("keyword", createNewKeywordRetriever)
	f.Register("hybrid", createNewHybridRetriever)
}
