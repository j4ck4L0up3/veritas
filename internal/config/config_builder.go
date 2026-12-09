package config

import (
	"charm.land/log/v2"
	"errors"
	"fmt"
	"github.com/j4ck4L0up3/veritas/internal/logger"
	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	defaultConfigFile = ".config/veritas/config.yaml"

	localhost     = "127.0.0.1"
	defaultPort   = 9001
	defaultTtl    = 86_400
	defaultLogLvl = "info"
	defaultLogFmt = "text"

	defaultDbPath      = ".local/share/veritas/veritas.db"
	defaultBinPath     = ".local/bin/veritas"
	defaultEnvPath     = ".config/veritas/.env"
	defaultLogPath     = ".local/share/veritas/veritas.log"
	defaultBlobPath    = ".local/share/veritas/blobs"
	defaultUploadPath  = ".local/share/veritas/uploads"
	defaultServicePath = ".config/systemd/user/veritas.service"

	VERITAS_CONFIG_PATH  = "VERITAS_CONFIG_PATH"
	VERITAS_DB_PATH      = "VERITAS_DB_PATH"
	VERITAS_BIN_PATH     = "VERITAS_BIN_PATH"
	VERITAS_ENV_PATH     = "VERITAS_ENV_PATH"
	VERITAS_LOG_PATH     = "VERITAS_LOG_PATH"
	VERITAS_BLOB_PATH    = "VERITAS_BLOB_PATH"
	VERITAS_UPLOAD_PATH  = "VERITAS_UPLOAD_PATH"
	VERITAS_SERVICE_PATH = "VERITAS_SERVICE_PATH"
	VERITAS_UPLOAD_TTL   = "VERITAS_UPLOAD_TTL"
	VERITAS_HOST         = "VERITAS_HOST"
	VERITAS_PORT         = "VERITAS_PORT"
	VERITAS_LOG_LEVEL    = "VERITAS_LOG_LEVEL"
	VERITAS_LOG_FORMAT   = "VERITAS_LOG_FORMAT"

	defaultEnvFileContents = `
	# Customizable veritas environment variables
	# Uncomment to override; paths are directories only
	# VERITAS_DB_PATH = ".local/share/veritas"
	# VERITAS_BIN_PATH = ".local/bin"
	# VERITAS_ENV_PATH = ".config/veritas"
	# VERITAS_LOG_PATH = ".local/share/veritas"
	# VERITAS_BLOB_PATH = ".local/share/veritas/blobs"
	# VERITAS_UPLOAD_PATH = ".local/share/veritas/uploads"
	# VERITAS_SERVICE_PATH = ".config/systemd/user"
	# VERITAS_UPLOAD_TTL = "86400"
	# VERITAS_HOST = "127.0.0.1"
	# VERITAS_PORT = "9001"
	# VERITAS_LOG_LEVEL = "info"
	# VERITAS_LOG_FORMAT = "text"
	`
)

var (
	ErrConflictingPort = errors.New("port less than 1024, may conflict with existing services")
	ErrInvalidPort     = errors.New("invalid port")
	ErrEmptyConfigPath = errors.New("no configuration path provided, loading defaults as needed")
	ErrNoConfig        = errors.New("no configuration found")
)

type ConfigBuilder struct {
	Host      string `yaml:"host"`
	Port      uint16 `yaml:"port"`
	UploadTTL uint64 `yaml:"upload_ttl"`
	LogLevel  string `yaml:"log_level"`
	LogFormat string `yaml:"log_format"`
	Slogger   logger.Logger
	Locations Locations `yaml:"locations"`
}

type Locations struct {
	DbPath      string `yaml:"db"`
	BinPath     string `yaml:"bin"`
	EnvPath     string `yaml:"env"`
	LogPath     string `yaml:"logs"`
	BlobPath    string `yaml:"blobs"`
	UploadPath  string `yaml:"uploads"`
	ServicePath string `yaml:"service"`
}

func (c *ConfigBuilder) new(home string) {
	locations := Locations{
		DbPath:      filepath.Join(home, defaultDbPath),
		BinPath:     filepath.Join(home, defaultBinPath),
		EnvPath:     filepath.Join(home, defaultEnvPath),
		LogPath:     filepath.Join(home, defaultLogPath),
		BlobPath:    filepath.Join(home, defaultBlobPath),
		UploadPath:  filepath.Join(home, defaultUploadPath),
		ServicePath: filepath.Join(home, defaultServicePath),
	}

	c.Host = localhost
	c.Port = defaultPort
	c.UploadTTL = defaultTtl
	c.LogLevel = defaultLogLvl
	c.LogFormat = defaultLogFmt
	c.Locations = locations
}

func (c *ConfigBuilder) build() *Config {
	if c == nil {
		panic(ErrNoConfig)
	}

	return &Config{ConfigBuilder: *c}
}

func (c *ConfigBuilder) loadDefaultConfigFile(home string) error {
	path := parseEnvPath(filepath.Join(home, defaultConfigFile))

	if err := c.loadConfigFile(path); err != nil {
		return err
	}

	return nil
}

func (c *ConfigBuilder) loadEnvConfigFile() error {
	if configPath := os.Getenv(VERITAS_CONFIG_PATH); configPath != "" {
		path := parseEnvPath(configPath)

		if err := c.loadConfigFile(path); err != nil {
			return err
		}

		return nil
	}

	return ErrEmptyConfigPath
}

func (c *ConfigBuilder) loadUserConfigFile() error {
	if configPath, _ := os.UserConfigDir(); configPath != "" {
		path := parseEnvPath(filepath.Join(configPath, "veritas", "config.yaml"))

		if err := c.loadConfigFile(path); err != nil {
			return err
		}

		return nil
	}

	return ErrEmptyConfigPath
}

func (c *ConfigBuilder) loadConfigFile(path string) error {
	if path == "" {
		return ErrEmptyConfigPath
	}

	yamlBytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	// validate config file
	schema, err := compileSchema()
	if err != nil {
		return err
	}

	if err := validate(schema, yamlBytes); err != nil {
		return err
	}

	err = yaml.Unmarshal(yamlBytes, c)
	if err != nil {
		return err
	}

	// check for env path vars
	c.Locations.DbPath = parseEnvPath(c.Locations.DbPath)
	c.Locations.BinPath = parseEnvPath(c.Locations.BinPath)
	c.Locations.EnvPath = parseEnvPath(c.Locations.EnvPath)
	c.Locations.LogPath = parseEnvPath(c.Locations.LogPath)
	c.Locations.BlobPath = parseEnvPath(c.Locations.BlobPath)
	c.Locations.UploadPath = parseEnvPath(c.Locations.UploadPath)
	c.Locations.ServicePath = parseEnvPath(c.Locations.ServicePath)

	// verify port
	validPort, err := verifiedPort(int(c.Port))
	if errors.Is(err, ErrConflictingPort) {
		log.Warn(err.Error())
	} else if err != nil {
		return err
	}

	c.Port = validPort

	return nil
}

func (c *ConfigBuilder) loadEnvFile(path string) error {
	if path == "" {
		return ErrEmptyConfigPath
	}

	if err := godotenv.Load(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	} else if errors.Is(err, os.ErrNotExist) {
		log.Infof("no env found at %s; creating default env file at that location now", path)

		err := os.MkdirAll(filepath.Dir(path), os.FileMode(0o700))
		if err != nil {
			return err
		}

		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer func() {
			if err := f.Close(); err != nil {
				log.Errorf("unable to close .env file at %s", path)
			}
		}()

		if _, err := f.Write([]byte(defaultEnvFileContents)); err != nil {
			return err
		}
	}

	return nil
}

func (c *ConfigBuilder) setEnvOverrides() error {
	if env := os.Getenv(VERITAS_DB_PATH); env != "" {
		c.Locations.DbPath = parseEnvPath(env)
	}
	if env := os.Getenv(VERITAS_BIN_PATH); env != "" {
		c.Locations.BinPath = parseEnvPath(env)
	}
	if env := os.Getenv(VERITAS_ENV_PATH); env != "" {
		c.Locations.EnvPath = parseEnvPath(env)
	}
	if env := os.Getenv(VERITAS_LOG_PATH); env != "" {
		c.Locations.LogPath = parseEnvPath(env)
	}
	if env := os.Getenv(VERITAS_BLOB_PATH); env != "" {
		c.Locations.BlobPath = parseEnvPath(env)
	}
	if env := os.Getenv(VERITAS_UPLOAD_PATH); env != "" {
		c.Locations.UploadPath = parseEnvPath(env)
	}
	if env := os.Getenv(VERITAS_SERVICE_PATH); env != "" {
		c.Locations.ServicePath = parseEnvPath(env)
	}
	if env := os.Getenv(VERITAS_HOST); env != "" {
		c.Host = parseEnvPath(env)
	}
	if env := os.Getenv(VERITAS_PORT); env != "" {
		port, err := strconv.Atoi(env)
		if err != nil {
			return fmt.Errorf("non-integer port assigned to VERITAS_PORT: %v", err)
		}

		validPort, err := verifiedPort(port)
		if errors.Is(err, ErrConflictingPort) {
			log.Warn(err.Error())
		} else if err != nil {
			return err
		}

		c.Port = validPort
	}
	if env := os.Getenv(VERITAS_UPLOAD_TTL); env != "" {
		ttl, err := strconv.Atoi(env)
		if err != nil {
			return fmt.Errorf("non-integer ttl assigned to VERITAS_UPLOAD_TTL: %v", err)
		}

		c.UploadTTL = uint64(ttl)
	}

	return nil
}

func (c *ConfigBuilder) loadFlags(flags *Flags) error {
	if err := c.loadConfigFile(flags.ConfigPathFlag); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("error: config file does not exist at %s", flags.ConfigPathFlag)
		} else if errors.Is(err, ErrEmptyConfigPath) {
			// do nothing, this is ok
		} else {
			return fmt.Errorf(
				"error: failed to load config file at %s: %v",
				flags.ConfigPathFlag,
				err,
			)
		}
	}

	if flags.LogPathFlag != "" {
		c.Locations.LogPath = flags.LogPathFlag
	}

	return nil
}

func (c *ConfigBuilder) initLogger() error {
	switch c.Locations.LogPath {
	case "stdout":
		c.Slogger = logger.New(os.Stdout, c.LogLevel, c.LogFormat)
		return nil
	case "stderr":
		c.Slogger = logger.New(os.Stderr, c.LogLevel, c.LogFormat)
		return nil
	}

	logFile, err := os.OpenFile(
		c.Locations.LogPath,
		os.O_WRONLY|os.O_CREATE,
		0o200,
	)

	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf(
			"error: unable to initialize logger from log file: %s",
			err,
		)
	}

	c.Slogger = logger.New(logFile, c.LogLevel, c.LogFormat)
	return nil
}

func homeDir() (string, error) {
	if h, err := os.UserHomeDir(); err == nil {
		return h, nil
	}
	if u, err := user.Current(); err == nil && u.HomeDir != "" {
		return u.HomeDir, nil
	}
	return "", errors.New("cannot determine home directory: set $HOME or %USERPROFILE%")
}

func verifiedPort(port int) (uint16, error) {
	if port < 0 || port > 65535 {
		return defaultPort, ErrInvalidPort
	}

	if port < 1024 {
		return uint16(port), ErrConflictingPort
	}

	return uint16(port), nil
}

func parseEnvPath(path string) string {
	if !strings.Contains(path, "$") {
		return path
	}

	prependSlash := path[0] == '/'
	finalPath := recurseEnv(path)

	if prependSlash {
		return "/" + finalPath
	}

	return finalPath
}

func recurseEnv(path string) string {
	// base case: no env var in parts
	if !strings.Contains(path, "$") {
		return path
	}

	parts := strings.Split(path, "/")

	for i := range parts {
		if strings.HasPrefix(parts[i], "$") {
			var ok bool
			parts[i], ok = os.LookupEnv(strings.TrimPrefix(parts[i], "$"))
			if !ok {
				// fails where read, not here
				return path
			}

			return recurseEnv(filepath.Join(parts...))
		}
	}

	return filepath.Join(parts...)
}
