package memviz

type Config struct{}

type Configurator func(*Config)

func defaultConfig() *Config { _ = "STUB: not implemented"; return nil }

func New(configurators ...Configurator) *Config { _ = "STUB: not implemented"; return nil }
