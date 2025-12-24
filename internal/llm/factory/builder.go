package factory

type ConfigBuilder struct {
	config Config
}

// NewConfigBuilder creates a new ConfigBuilder with the specified service type
func NewConfigBuilder(serviceType string) *ConfigBuilder {
	return &ConfigBuilder{
		config: Config{
			ServiceType: serviceType,
		},
	}
}

// WithServiceType sets the service type in the config
func (b *ConfigBuilder) WithServiceType(serviceType string) *ConfigBuilder {
	b.config.ServiceType = serviceType
	return b
}

// WithAPIKey sets the API key in the config
func (b *ConfigBuilder) WithAPIKey(apiKey string) *ConfigBuilder {
	b.config.APIKey = apiKey
	return b
}

// WithModelName sets the model name in the config
func (b *ConfigBuilder) WithModelName(modelName string) *ConfigBuilder {
	b.config.ModelName = modelName
	return b
}

// WithAppID sets the app ID in the config
func (b *ConfigBuilder) WithAppID(appID string) *ConfigBuilder {
	b.config.AppID = appID
	return b
}

// WithAppReference sets the app reference in the config
func (b *ConfigBuilder) WithAppReference(appReference string) *ConfigBuilder {
	b.config.AppReference = appReference
	return b
}

// WithHost sets the host in the config
func (b *ConfigBuilder) WithHost(host string) *ConfigBuilder {
	b.config.Host = host
	return b
}

// Build returns the constructed Config
func (b *ConfigBuilder) Build() Config {
	return b.config
}
