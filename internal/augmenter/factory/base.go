package factory

import (
	"sync"

	"github.com/grandblue1/gorag/internal/augmenter/base"
	baseFactory "github.com/grandblue1/gorag/pkg/factory"
)

type Config struct {
	ServiceType  string
	SystemPrompt string
}

type AugmenterFactory struct {
	*baseFactory.Factory[base.AugmenterService, Config]
}

var (
	globalFactory *AugmenterFactory
	once          sync.Once
)

func GetFactory() *AugmenterFactory {
	once.Do(func() {
		globalFactory = &AugmenterFactory{
			Factory: baseFactory.NewFactory[base.AugmenterService, Config]("AugmenterFactory"),
		}
		globalFactory.registerDefaults()
	})

	return globalFactory
}

func (f *AugmenterFactory) Create(config Config) (base.AugmenterService, error) {
	return f.Factory.Create(config.ServiceType, config)
}

func (f *AugmenterFactory) registerDefaults() {
	f.Register("basic", createBasicAugmenter)
}
