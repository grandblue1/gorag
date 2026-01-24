package factory

import (
	"github.com/grandblue1/gorag/internal/loader/base"
	"github.com/grandblue1/gorag/internal/loader/implementations"
)

// createElasticLoader creates an instance of ElasticLoader.
func createElasticLoader(config Config) (base.LoaderService, error) {
	return implementations.NewElasticLoader(config.indexerService), nil
}

// createQdrantLoader creates an instance of QdrantLoader.
func createQdrantLoader(config Config) (base.LoaderService, error) {
	return implementations.NewQdrantLoader(config.vectordbService), nil
}

// createRegularLoader creates an instance of RegularLoader (indexes to both Qdrant and Elasticsearch).
func createRegularLoader(config Config) (base.LoaderService, error) {
	elasticLoader := implementations.NewElasticLoader(config.indexerService)
	qdrantLoader := implementations.NewQdrantLoader(config.vectordbService)
	return implementations.NewRegularLoader(elasticLoader, qdrantLoader), nil
}
