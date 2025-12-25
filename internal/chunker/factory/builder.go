package factory

type ConfigBuilder struct {
	config Config
}

func NewConfigBuilder() *ConfigBuilder {
	return &ConfigBuilder{
		config: Config{
			ChunkSize:    800,
			ChunkOverlap: 200,
		},
	}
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
