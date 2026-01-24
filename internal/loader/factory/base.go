package factory

import (
	"sync"

	indexerBase "github.com/grandblue1/gorag/internal/indexer/base"
	"github.com/grandblue1/gorag/internal/loader/base"
	vectordbBase "github.com/grandblue1/gorag/internal/vectordb/base"
	baseFactory "github.com/grandblue1/gorag/pkg/factory"
)

type Config struct {
	ServiceType     string
	indexerService  indexerBase.IndexerService
	vectordbService vectordbBase.VectorDBService
}

type LoaderFactory struct {
	*baseFactory.Factory[base.LoaderService, Config]
}

var (
	globalFactory *LoaderFactory
	once          sync.Once
)

func GetFactory() *LoaderFactory {
	once.Do(func() {
		globalFactory = &LoaderFactory{
			Factory: baseFactory.NewFactory[base.LoaderService, Config]("LoaderFactory"),
		}
		globalFactory.registerDefaults()
	})

	return globalFactory
}

func (f *LoaderFactory) Create(config Config) (base.LoaderService, error) {
	return f.Factory.Create(config.ServiceType, config)
}

func (f *LoaderFactory) registerDefaults() {
	f.Register("elastic_loader", createElasticLoader)
	f.Register("qdrant_loader", createQdrantLoader)
	f.Register("regular_loader", createRegularLoader)
}
