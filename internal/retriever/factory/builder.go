package factory

import (
	embedding "github.com/grandblue1/gorag/internal/embedding/base"
	indexer "github.com/grandblue1/gorag/internal/indexer/base"
	vectordb "github.com/grandblue1/gorag/internal/vectordb/base"
)

type ConfigBuilder struct {
	cfg *Config
}

func NewConfigBuilder() *ConfigBuilder {
	return &ConfigBuilder{cfg: &Config{
		ServiceType:    "vector",
		K:              60.0,
		ScoreThreshold: 0.3, // Default minimum similarity threshold (30%)
	}}
}

func (b *ConfigBuilder) SetServiceType(retrieverType string) *ConfigBuilder {
	b.cfg.ServiceType = retrieverType
	return b
}

func (b *ConfigBuilder) SetVectordbService(vdbService vectordb.VectorDBService) *ConfigBuilder {
	b.cfg.vectordbService = vdbService
	return b
}

func (b *ConfigBuilder) SetIndexerService(indexerService indexer.IndexerService) *ConfigBuilder {
	b.cfg.indexerService = indexerService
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

func (b *ConfigBuilder) SetScoreThreshold(threshold float32) *ConfigBuilder {
	b.cfg.ScoreThreshold = threshold
	return b
}

func (b *ConfigBuilder) Build() Config {
	return *b.cfg
}
