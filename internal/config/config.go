package config

import (
	"charm.land/log/v2"
	"errors"
	"os"
)

type Config struct {
	ConfigBuilder
}

type Flags struct {
	ConfigPathFlag string
	LogPathFlag    string
}

// load config with predence of flags > env > yaml file > default
func Load(flags *Flags) *Config {
	var config *Config
	var builder *ConfigBuilder

	err := builder.new()
	if err != nil {
		log.Fatal("error", err.Error())
	}

	log.Debug("config-flag", flags.ConfigPathFlag)

	configFile, err := getConfigPath()
	if err != nil {
		log.Warnf(
			"Unable to load config file from expected locations. Will proceed to flags, then fallback to defaults where necessary: %v",
			err,
		)
	}
	log.Debug("config-file", configFile)

	err = builder.loadConfigFile(configFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Warnf("config file does not exist at %s", configFile)
			log.Info("run 'veritas init config' to generate a default config file")
		} else if errors.Is(err, ErrEmptyConfigPath) {
			log.Warn(err.Error())
		} else {
			log.Fatalf("error: failed to load config file at %s: %v", configFile, err)
		}
	}

	if err := builder.setEnvOverrides(); err != nil {
		log.Fatalf("error: failed to set environment overrides: %v", err)
	}

	if err := builder.loadFlags(flags); err != nil {
		log.Fatal("error", err)
	}

	if err := builder.initLogger(); err != nil {
		log.Fatal("error", err.Error())
	}

	config = builder.build()

	return config
}
