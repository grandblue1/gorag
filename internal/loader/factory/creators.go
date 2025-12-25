package factory

import (
	"github.com/grandblue1/gorag/internal/loader/base"
	"github.com/grandblue1/gorag/internal/loader/implementations"
)

// createElasticLoader creates an instance of ElasticLoader.
func createElasticLoader(config Config) (base.LoaderService, error) {
	return implementations.NewElasticLoader(config.indexerService), nil
}
