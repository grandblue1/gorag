package factory

type ConfigBuilder struct {
	config Config
}

func NewConfigBuilder(ServiceType string) *ConfigBuilder {
	return &ConfigBuilder{
		config: Config{
			ServiceType:  ServiceType,
			ChunkSize:    800,
			ChunkOverlap: 200,
		},
	}
}

func (cb *ConfigBuilder) SetServiceType(serviceType string) *ConfigBuilder {
	cb.config.ServiceType = serviceType
	return cb
}

func (cb *ConfigBuilder) SetChunkSize(size int) *ConfigBuilder {
	cb.config.ChunkSize = size
	return cb
}

func (cb *ConfigBuilder) SetChunkOverlap(overlap int) *ConfigBuilder {
	cb.config.ChunkOverlap = overlap
	return cb
}

func (cb *ConfigBuilder) Build() Config {
	return cb.config
}
