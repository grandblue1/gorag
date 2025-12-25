package factory

type ConfigBuilder struct {
	config Config
}

func NewConfigBuilder(serviceType string) *ConfigBuilder {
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

func (b *ConfigBuilder) WithUsername(username string) *ConfigBuilder {
	b.config.Username = username
	return b
}

func (b *ConfigBuilder) WithPassword(password string) *ConfigBuilder {
	b.config.Password = password
	return b
}

func (b *ConfigBuilder) WithIndex(index string) *ConfigBuilder {
	b.config.Index = index
	return b
}

func (b *ConfigBuilder) Build() Config {
	return b.config
}
