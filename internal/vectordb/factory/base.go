package factory

import (
	"sync"

	"github.com/grandblue1/gorag/internal/vectordb/base"
	baseFactory "github.com/grandblue1/gorag/pkg/factory"
)

type Config struct {
	ServiceType    string
	Address        string
	CollectionName string
}

type VectorDBFactory struct {
	*baseFactory.Factory[base.VectorDBService, Config]
}

var (
	globalFactory *VectorDBFactory
	once          sync.Once
)

func GetFactory() *VectorDBFactory {
	once.Do(func() {
		globalFactory = &VectorDBFactory{
			Factory: baseFactory.NewFactory[base.VectorDBService, Config]("VectorDBFactory"),
		}
		globalFactory.registerDefaults()
	})

	return globalFactory
}

func (f *VectorDBFactory) Create(config Config) (base.VectorDBService, error) {
	return f.Factory.Create(config.ServiceType, config)
}

func (f *VectorDBFactory) registerDefaults() {
	f.Register("qdrant", createQDrantVectorDB)
}
