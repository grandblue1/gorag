package factory

type Config struct {
	// Common fields
	ServiceType string

	// OpenAI specific
	APIKey string

	// OpenRouter specific
	AppID        string
	AppReference string
	ModelName    string

	// ONNX specific
	ModelPath     string
	TokenizerPath string
	PoolSize      int
}

// ConfigBuilder provides a fluent interface for building EmbeddingConfig
type ConfigBuilder struct {
	config Config
}

// NewConfigBuilder creates a new config builder
func NewConfigBuilder(serviceType string) *ConfigBuilder {
	return &ConfigBuilder{
		config: Config{
			ServiceType: serviceType,
		},
	}
}

// WithAPIKey sets the API key
func (cb *ConfigBuilder) WithAPIKey(apiKey string) *ConfigBuilder {
	cb.config.APIKey = apiKey
	return cb
}

// WithAppID sets the application ID (for OpenRouter)
func (cb *ConfigBuilder) WithAppID(appID string) *ConfigBuilder {
	cb.config.AppID = appID
	return cb
}

// WithAppReference sets the application reference (for OpenRouter)
func (cb *ConfigBuilder) WithAppReference(appReference string) *ConfigBuilder {
	cb.config.AppReference = appReference
	return cb
}

// WithModelName sets the model name
func (cb *ConfigBuilder) WithModelName(modelName string) *ConfigBuilder {
	cb.config.ModelName = modelName
	return cb
}

// WithModelPath sets the model path (for ONNX)
func (cb *ConfigBuilder) WithModelPath(modelPath string) *ConfigBuilder {
	cb.config.ModelPath = modelPath
	return cb
}

// WithTokenizerPath sets the tokenizer path (for ONNX)
func (cb *ConfigBuilder) WithTokenizerPath(tokenizerPath string) *ConfigBuilder {
	cb.config.TokenizerPath = tokenizerPath
	return cb
}

// WithPoolSize sets the pool size (for ONNX)
func (cb *ConfigBuilder) WithPoolSize(poolSize int) *ConfigBuilder {
	cb.config.PoolSize = poolSize
	return cb
}

func (cb *ConfigBuilder) Build() Config {
	return cb.config
}
