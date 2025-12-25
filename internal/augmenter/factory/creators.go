package factory

import (
	"github.com/grandblue1/gorag/internal/augmenter/base"
	"github.com/grandblue1/gorag/internal/augmenter/implementations"
)

func createBasicAugmenter(config Config) (base.AugmenterService, error) {
	if config.SystemPrompt != "" {
		return implementations.NewBasicAugmenterWithPrompt(config.SystemPrompt), nil
	}
	return implementations.NewBasicAugmenter(), nil
}
