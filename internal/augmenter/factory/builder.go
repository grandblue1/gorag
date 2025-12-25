package factory

type ConfigBuilder struct {
	cfg *Config
}

func NewConfigBuilder() *ConfigBuilder {
	return &ConfigBuilder{
		cfg: &Config{
			ServiceType: "basic",
		},
	}
}

func (b *ConfigBuilder) ServiceType(serviceType string) *ConfigBuilder {
	b.cfg.ServiceType = serviceType
	return b
}

func (b *ConfigBuilder) SystemPrompt(prompt string) *ConfigBuilder {
	b.cfg.SystemPrompt = prompt
	return b
}

func (b *ConfigBuilder) Build() Config {
	return *b.cfg
}
