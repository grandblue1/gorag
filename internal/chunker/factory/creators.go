package factory

import (
	"github.com/grandblue1/gorag/internal/chunker/base"
	"github.com/grandblue1/gorag/internal/chunker/implementations"
)

// createTextSplitter creates a TextSplitter chunker with the given configuration.
func createTextSplitter(config Config) (base.ChunkerService, error) {
	return implementations.NewTextSplitter(config.ChunkSize, config.ChunkOverlap), nil
}
