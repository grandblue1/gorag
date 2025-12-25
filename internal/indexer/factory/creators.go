package factory

import (
	"fmt"

	"github.com/grandblue1/gorag/internal/indexer/base"
	"github.com/grandblue1/gorag/internal/indexer/implementations"
)

func createElasticSearchIndexer(config Config) (base.IndexerService, error) {
	if config.Address == "" {
		return nil, fmt.Errorf("Address is required for ElasticSearch indexer")
	}
	if config.Index == "" {
		return nil, fmt.Errorf("Index is required for ElasticSearch indexer")
	}

	return implementations.NewElasticSearchIndexer(
		config.Address,
		config.Username,
		config.Password,
		config.Index,
	)
}
