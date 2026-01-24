package factory

import (
	indexerBase "github.com/grandblue1/gorag/internal/indexer/base"
	vectordbBase "github.com/grandblue1/gorag/internal/vectordb/base"
)

type ConfigBuilder struct {
	config Config
}

func NewConfigBuilder(ServiceType string) *ConfigBuilder {
	return &ConfigBuilder{
		config: Config{
			ServiceType: ServiceType,
		},
	}
}

func (cb *ConfigBuilder) WithServiceType(serviceType string) *ConfigBuilder {
	cb.config.ServiceType = serviceType
	return cb
}

func (cb *ConfigBuilder) WithIndexerService(indexerService indexerBase.IndexerService) *ConfigBuilder {
	cb.config.indexerService = indexerService
	return cb
}

func (cb *ConfigBuilder) WithVectorDBService(vectordbService vectordbBase.VectorDBService) *ConfigBuilder {
	cb.config.vectordbService = vectordbService
	return cb
}

func (cb *ConfigBuilder) Build() Config {
	return cb.config
}
