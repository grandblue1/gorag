package factory

import (
	"fmt"

	"github.com/grandblue1/gorag/internal/vectordb/base"
	"github.com/grandblue1/gorag/internal/vectordb/implementations"
)

// VectorDBCreator defines a function type for creating vector database clients.
type VectorDBCreator func(config Config) (base.VectorDBInterface, error)

// createQDrantVectorDB creates a QDrant vector database client based on the provided configuration.
func createQDrantVectorDB(config Config) (base.VectorDBInterface, error) {
	if config.Address == "" {
		return nil, fmt.Errorf(" Address is required for QDrant vector database")
	}
	if config.CollectionName == "" {
		return nil, fmt.Errorf(" CollectionName is required for QDrant vector database")
	}

	return implementations.NewQDrantClient(config.Address, config.CollectionName)
}
