package configuration

import (
	"log"
	"runtime"
)

type Config struct {
	ListenPort *int
	ListenAddr *string
}

type ConfigSource struct
{
	name string
	createHandle func() *Config
	config *Config
}

var configurationSources []ConfigSource = []ConfigSource{
	{
		name: "EnvConfig",
		createHandle: NewEnvConfig,
		config: nil,
	},
}

var GlobalConfig *Config = nil

func InitGlobalConfig() {
	for i := 0; i < len(configurationSources); i++ {
		log.Printf("Start parsing config data from source %s", configurationSources[i].name)

		configurationSources[i].config = configurationSources[i].createHandle()
	}

	GlobalConfig = MergeConfigsFromAnySources()

	UnlinkMemoryStructs()
}

func MergeConfigsFromAnySources() *Config {
	var config Config = *configurationSources[0].config

	for i := 1; i < len(configurationSources); i++ {
		if configurationSources[i].config.ListenPort != nil {
			configurationSources[i].config.ListenPort = configurationSources[i - 1].config.ListenPort
		}

		if configurationSources[i].config.ListenAddr != nil {
			configurationSources[i].config.ListenAddr = configurationSources[i - 1].config.ListenAddr
		}
	}

	return &config
}

func UnlinkMemoryStructs() {
	for _, configSource := range configurationSources {
		log.Printf("Unlink config from source %s", configSource.name)

		configSource.config = nil
	}

	configurationSources = nil

	runtime.GC()
}