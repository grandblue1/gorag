package factory

import (
	"fmt"

	"github.com/grandblue1/gorag/internal/vectordb/base"
	"github.com/grandblue1/gorag/internal/vectordb/implementations"
)

func createQDrantVectorDB(config Config) (base.VectorDBService, error) {
	if config.Address == "" {
		return nil, fmt.Errorf("Address is required for QDrant vector database")
	}
	if config.CollectionName == "" {
		return nil, fmt.Errorf("CollectionName is required for QDrant vector database")
	}

	return implementations.NewQDrantClient(config.Address, config.CollectionName)
}
