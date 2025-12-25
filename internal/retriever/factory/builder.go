package factory

import (
	"github.com/grandblue1/gorag/internal/db"
	embedding "github.com/grandblue1/gorag/internal/embedding/base"
	vectordb "github.com/grandblue1/gorag/internal/vectordb/base"
)

type ConfigBuilder struct {
	cfg *Config
}

func NewConfigBuilder() *ConfigBuilder {
	return &ConfigBuilder{cfg: &Config{
		ServiceType: "vector",
		K:           60.0,
	}}
}

func (b *ConfigBuilder) SetServiceType(retrieverType string) *ConfigBuilder {
	b.cfg.ServiceType = retrieverType
	return b
}

func (b *ConfigBuilder) SetVectordbService(vdbService vectordb.VectorDBInterface) *ConfigBuilder {
	b.cfg.vectordbService = vdbService
	return b
}

func (b *ConfigBuilder) SetDbService(dbService *db.ElasticSearchDB) *ConfigBuilder {
	b.cfg.dbService = dbService
	return b
}

func (b *ConfigBuilder) SetEmbeddingService(embService embedding.EmbeddingService) *ConfigBuilder {
	b.cfg.embeddingService = embService
	return b
}

func (b *ConfigBuilder) SetK(k float64) *ConfigBuilder {
	b.cfg.K = k
	return b
}

func (b *ConfigBuilder) Build() Config {
	return *b.cfg
}
