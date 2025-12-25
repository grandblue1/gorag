package factory

type ConfigBuilder struct {
	config Config
}

func newConfigBuilder(serviceType string) *ConfigBuilder {
	return &ConfigBuilder{
		config: Config{
			ServiceType: serviceType,
		},
	}
}

func (b *ConfigBuilder) WithAddress(address string) *ConfigBuilder {
	b.config.Address = address
	return b
}

func (b *ConfigBuilder) WithCollectionName(name string) *ConfigBuilder {
	b.config.CollectionName = name
	return b
}

func (b *ConfigBuilder) Build() Config {
	return b.config
}
