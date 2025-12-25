package factory

import (
	"sync"

	"github.com/grandblue1/gorag/internal/indexer/base"
	baseFactory "github.com/grandblue1/gorag/pkg/factory"
)

type Config struct {
	ServiceType string

	// ElasticSearch specific
	Address  string
	Username string
	Password string
	Index    string
}

type IndexerFactory struct {
	*baseFactory.Factory[base.IndexerService, Config]
}

var (
	globalFactory *IndexerFactory
	once          sync.Once
)

func GetFactory() *IndexerFactory {
	once.Do(func() {
		globalFactory = &IndexerFactory{
			Factory: baseFactory.NewFactory[base.IndexerService, Config]("IndexerFactory"),
		}
		globalFactory.registerDefaults()
	})

	return globalFactory
}

func (f *IndexerFactory) Create(config Config) (base.IndexerService, error) {
	return f.Factory.Create(config.ServiceType, config)
}

func (f *IndexerFactory) registerDefaults() {
	f.Register("elasticsearch", createElasticSearchIndexer)
}
