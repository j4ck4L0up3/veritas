package config

import (
	"errors"
	"fmt"
	"os"

	"charm.land/log/v2"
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
	var builder ConfigBuilder

	home, err := homeDir()
	if err != nil {
		log.Fatalf("error: failed to get home directory: %v", err.Error())
	}

	builder.new(home)

	err = builder.loadDefaultConfigFile(home)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Warn("default config file does not exist")
			log.Info("run 'veritas init config' to generate a default config file")
		} else if errors.Is(err, ErrEmptyConfigPath) {
			log.Warn(err.Error(), "path", fmt.Sprint("~/", defaultConfigFile))
		} else {
			log.Fatalf("error: failed to load config file: %v", err)
		}
	}

	err = builder.loadUserConfigFile()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Warn("user config file does not exist")
			log.Info("run 'veritas init config' to generate a default config file")
		} else if errors.Is(err, ErrEmptyConfigPath) {
			log.Warn(err.Error(), "path", "XDG_CONFIG_HOME/veritas/config.yaml")
		} else {
			log.Fatalf("error: failed to load config file: %v", err)
		}
	}

	err = builder.loadEnvFile(builder.Locations.EnvPath)
	if err != nil {
		log.Fatalf("error: failed to load .env file: %v", err)
	}

	err = builder.loadEnvConfigFile()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Warn("VERITAS_CONFIG_PATH does not exist")
			log.Info("run 'veritas init config' to generate a default config file")
		} else if errors.Is(err, ErrEmptyConfigPath) {
			log.Warn(err.Error(), "path_not_found_in", "VERITAS_CONFIG_PATH")
		} else {
			log.Fatalf("error: failed to load VERITAS_CONFIG_PATH: %v", err)
		}
	}

	if err := builder.setEnvOverrides(); err != nil {
		log.Fatalf("error: failed to set environment overrides: %v", err)
	}

	if err := builder.loadFlags(flags); err != nil {
		log.Fatal(err.Error())
	}

	if err := builder.initLogger(); err != nil {
		log.Fatal(err.Error())
	}

	config = builder.build()

	return config
}
