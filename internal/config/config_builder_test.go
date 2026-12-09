package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setHomeEnvHelper(t *testing.T) string {
	t.Helper()
	home := t.TempDir()

	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	return home
}

func setValidConfigEnv(t *testing.T, home string) {
	t.Helper()

	t.Setenv(VERITAS_DB_PATH, filepath.Join(home, ".veritas/db"))
	t.Setenv(VERITAS_BIN_PATH, filepath.Join(home, ".veritas/bin"))
	t.Setenv(VERITAS_ENV_PATH, filepath.Join(home, ".veritas/env"))
	t.Setenv(VERITAS_LOG_PATH, filepath.Join(home, ".veritas/log"))
	t.Setenv(VERITAS_BLOB_PATH, filepath.Join(home, ".veritas/blob"))
	t.Setenv(VERITAS_UPLOAD_PATH, filepath.Join(home, ".veritas/upload"))
	t.Setenv(VERITAS_SERVICE_PATH, filepath.Join(home, ".veritas/services"))
}

func setInvalidConfigEnv(t *testing.T) {
	t.Helper()

	t.Setenv(VERITAS_DB_PATH, "db path")
	t.Setenv(VERITAS_BIN_PATH, "bin path")
	t.Setenv(VERITAS_ENV_PATH, "env path")
	t.Setenv(VERITAS_LOG_PATH, "log path")
	t.Setenv(VERITAS_BLOB_PATH, "blob path")
	t.Setenv(VERITAS_UPLOAD_PATH, "upload path")
	t.Setenv(VERITAS_SERVICE_PATH, "service path")
}

func setParseEnvHelper(t *testing.T) {
	t.Helper()

	t.Setenv("LOCAL", "$HOME/.local")
	t.Setenv("PROJECTS", "projects")
	t.Setenv("VERITAS", "bin/veritas")
}

func setValidFullConfigFile(t *testing.T, pathArgs ...string) {
	t.Helper()
	contents := `---
host: "127.0.0.1"
port: 9002
upload_ttl: 86_400
log_level: "debug"
log_format: "json"
locations:
  db: ".veritas/db"
  bin: ".veritas/bin"
  env: ".veritas"
  logs: ".veritas"
  blobs: ".veritas/blobs"
  uploads: ".veritas/uploads"
  service: ".veritas/service"`

	path := filepath.Join(pathArgs...)

	err := os.MkdirAll(filepath.Dir(path), os.FileMode(0o700))
	require.NoError(t, err)

	f, err := os.Create(path)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	_, err = f.WriteString(contents)
	require.NoError(t, err)
	require.NoError(t, f.Sync())
}

func setValidPartialConfigFile(t *testing.T, pathArgs ...string) {
	t.Helper()
	contents := `---
host: "127.0.0.1"
log_level: "debug"
log_format: "json"
locations:
  db: ".veritas/db"
  blobs: ".veritas/blobs"
  uploads: ".veritas/uploads"
  service: ".veritas/service"`

	path := filepath.Join(pathArgs...)

	err := os.MkdirAll(filepath.Dir(path), os.FileMode(0o700))
	require.NoError(t, err)

	f, err := os.Create(path)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	_, err = f.WriteString(contents)
	require.NoError(t, err)
	require.NoError(t, f.Sync())
}

func setInvalidConfigFile(t *testing.T, pathArgs ...string) {
	t.Helper()
	contents := `---
host: 127001
port: "9002"
upload_ttl: 86_400
log_level: "cool" 
log_format: "json"
locations:
  db: ".veritas /db"
  bin: ".veritas bin"
  env: ".veritas"
  logs: ".veritas"
  blobs: ".veritas/blobs"
  uploads: ".veritas/uploads"
  service: ".veritas/service"`

	path := filepath.Join(pathArgs...)

	err := os.MkdirAll(filepath.Dir(path), os.FileMode(0o700))
	require.NoError(t, err)

	f, err := os.Create(path)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	_, err = f.WriteString(contents)
	require.NoError(t, err)
	require.NoError(t, f.Sync())
}

func TestNoConfig(t *testing.T) {
	var builder *ConfigBuilder
	assert.PanicsWithError(t, ErrNoConfig.Error(), func() { builder.build() })
}

func TestDefaultConfig(t *testing.T) {
	home := setHomeEnvHelper(t)
	var builder ConfigBuilder

	builder.new(home)
	assert.NotNil(t, builder)

	config := builder.build()
	assert.NotNil(t, config)

	assert.NotNil(t, config.Host)
	assert.NotNil(t, config.Port)
	assert.NotNil(t, config.UploadTTL)
	assert.NotNil(t, config.LogLevel)
	assert.NotNil(t, config.LogFormat)

	assert.NotNil(t, config.Locations)
	assert.NotNil(t, config.Locations.DbPath)
	assert.NotNil(t, config.Locations.BinPath)
	assert.NotNil(t, config.Locations.EnvPath)
	assert.NotNil(t, config.Locations.LogPath)
	assert.NotNil(t, config.Locations.BlobPath)
	assert.NotNil(t, config.Locations.UploadPath)
	assert.NotNil(t, config.Locations.ServicePath)
}

func TestLoadValidFullConfigFileFromDefaultPath(t *testing.T) {
	home := setHomeEnvHelper(t)
	setValidFullConfigFile(t, home, defaultConfigFile)

	var builder ConfigBuilder

	err := builder.loadDefaultConfigFile(home)
	assert.NoError(t, err)

	config := builder.build()
	assert.NotNil(t, config)

	assert.Equal(t, "127.0.0.1", config.Host)
	assert.Equal(t, uint16(9002), config.Port)
	assert.Equal(t, uint64(86_400), config.UploadTTL)
	assert.Equal(t, "debug", config.LogLevel)
	assert.Equal(t, "json", config.LogFormat)

	assert.Equal(t, ".veritas/db", config.Locations.DbPath)
	assert.Equal(t, ".veritas/bin", config.Locations.BinPath)
	assert.Equal(t, ".veritas", config.Locations.EnvPath)
	assert.Equal(t, ".veritas", config.Locations.LogPath)
	assert.Equal(t, ".veritas/blobs", config.Locations.BlobPath)
	assert.Equal(t, ".veritas/uploads", config.Locations.UploadPath)
	assert.Equal(t, ".veritas/service", config.Locations.ServicePath)
}

func TestLoadValidPartialConfigFileFromDefaultPath(t *testing.T) {
	home := setHomeEnvHelper(t)
	setValidPartialConfigFile(t, home, defaultConfigFile)

	var builder ConfigBuilder

	err := builder.loadDefaultConfigFile(home)
	assert.NoError(t, err)

	config := builder.build()
	assert.NotNil(t, config)

	assert.Equal(t, "127.0.0.1", config.Host)
	assert.Equal(t, uint16(0), config.Port)
	assert.Equal(t, uint64(0), config.UploadTTL)
	assert.Equal(t, "debug", config.LogLevel)
	assert.Equal(t, "json", config.LogFormat)

	assert.Equal(t, ".veritas/db", config.Locations.DbPath)
	assert.Equal(t, "", config.Locations.BinPath)
	assert.Equal(t, "", config.Locations.EnvPath)
	assert.Equal(t, "", config.Locations.LogPath)
	assert.Equal(t, ".veritas/blobs", config.Locations.BlobPath)
	assert.Equal(t, ".veritas/uploads", config.Locations.UploadPath)
	assert.Equal(t, ".veritas/service", config.Locations.ServicePath)
}

func TestInvalidConfigFileFromDefaultPath(t *testing.T) {
	home := setHomeEnvHelper(t)
	setInvalidConfigFile(t, home, defaultConfigFile)

	var builder ConfigBuilder

	err := builder.loadDefaultConfigFile(home)
	assert.Error(t, err)
}

func TestValidFullConfigFileFromUserPath(t *testing.T) {
	_ = setHomeEnvHelper(t)
	configPath, err := os.UserConfigDir()
	assert.NoError(t, err)
	setValidFullConfigFile(t, configPath, "veritas", "config.yaml")

	var builder ConfigBuilder

	err = builder.loadUserConfigFile()
	assert.NoError(t, err)

	config := builder.build()
	assert.NotNil(t, config)

	assert.Equal(t, "127.0.0.1", config.Host)
	assert.Equal(t, uint16(9002), config.Port)
	assert.Equal(t, uint64(86_400), config.UploadTTL)
	assert.Equal(t, "debug", config.LogLevel)
	assert.Equal(t, "json", config.LogFormat)

	assert.Equal(t, ".veritas/db", config.Locations.DbPath)
	assert.Equal(t, ".veritas/bin", config.Locations.BinPath)
	assert.Equal(t, ".veritas", config.Locations.EnvPath)
	assert.Equal(t, ".veritas", config.Locations.LogPath)
	assert.Equal(t, ".veritas/blobs", config.Locations.BlobPath)
	assert.Equal(t, ".veritas/uploads", config.Locations.UploadPath)
	assert.Equal(t, ".veritas/service", config.Locations.ServicePath)
}

func TestValidPartialConfigFileFromUserPath(t *testing.T) {
	_ = setHomeEnvHelper(t)
	configPath, err := os.UserConfigDir()
	assert.NoError(t, err)
	setValidPartialConfigFile(t, configPath, "veritas", "config.yaml")

	var builder ConfigBuilder

	err = builder.loadUserConfigFile()
	assert.NoError(t, err)

	config := builder.build()
	assert.NotNil(t, config)

	assert.Equal(t, "127.0.0.1", config.Host)
	assert.Equal(t, uint16(0), config.Port)
	assert.Equal(t, uint64(0), config.UploadTTL)
	assert.Equal(t, "debug", config.LogLevel)
	assert.Equal(t, "json", config.LogFormat)

	assert.Equal(t, ".veritas/db", config.Locations.DbPath)
	assert.Equal(t, "", config.Locations.BinPath)
	assert.Equal(t, "", config.Locations.EnvPath)
	assert.Equal(t, "", config.Locations.LogPath)
	assert.Equal(t, ".veritas/blobs", config.Locations.BlobPath)
	assert.Equal(t, ".veritas/uploads", config.Locations.UploadPath)
	assert.Equal(t, ".veritas/service", config.Locations.ServicePath)
}

func TestInvalidConfigFileFromUserPath(t *testing.T) {
	_ = setHomeEnvHelper(t)
	configPath, err := os.UserConfigDir()
	assert.NoError(t, err)
	setInvalidConfigFile(t, configPath, "veritas", "config.yaml")

	var builder ConfigBuilder

	err = builder.loadUserConfigFile()
	assert.Error(t, err)
}

func TestLoadValidEnvFile(t *testing.T) {
	var builder ConfigBuilder

	p := filepath.Join(t.TempDir(), ".env")
	require.NoError(t, os.WriteFile(p, []byte("VERITAS_PORT=9001\n"), 0o600))

	t.Setenv("VERITAS_PORT", "")       // saves original, restores after test
	err := os.Unsetenv("VERITAS_PORT") // Load skips vars already set
	require.NoError(t, err)

	require.NoError(t, builder.loadEnvFile(p))
	assert.Equal(t, "9001", os.Getenv("VERITAS_PORT"))
}

func TestLoadEnvMissingInEnvFile(t *testing.T) {
	var builder ConfigBuilder

	p := filepath.Join(t.TempDir(), "nope.env")
	assert.NoError(t, builder.loadEnvFile(p)) // missing = fine
}

func TestLoadEnvFileDoesNotOverrideExisting(t *testing.T) {
	var builder ConfigBuilder

	p := filepath.Join(t.TempDir(), ".env")
	require.NoError(t, os.WriteFile(p, []byte("VERITAS_PORT=9001\n"), 0o600))

	t.Setenv("VERITAS_PORT", "1234") // already set

	require.NoError(t, builder.loadEnvFile(p))
	assert.Equal(t, "1234", os.Getenv("VERITAS_PORT"))
}

func TestLoadEnvFileMissingPath(t *testing.T) {
	var builder ConfigBuilder

	assert.Equal(t, ErrEmptyConfigPath, builder.loadEnvFile(""))
}

// TODO: make validatePath helper first
func TestValidSetEnvOverrides(t *testing.T) {}

func TestInvalidSetEnvOverrides(t *testing.T) {}

func TestVerifiedPort(t *testing.T) {
	tests := []struct {
		name         string
		port         int
		expectedPort uint16
		expectedErr  error
	}{
		{
			name:         "possible conflicting port",
			port:         80,
			expectedPort: 80,
			expectedErr:  ErrConflictingPort,
		},
		{name: "minimum valid port", port: 1024, expectedPort: 1024, expectedErr: nil},

		{name: "maximum valid port", port: 65535, expectedPort: 65535, expectedErr: nil},
		{
			name:         "negative invalid port",
			port:         -1,
			expectedPort: defaultPort,
			expectedErr:  ErrInvalidPort,
		},
		{
			name:         "beyond max invalid port",
			port:         65536,
			expectedPort: defaultPort,
			expectedErr:  ErrInvalidPort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := verifiedPort(tt.port)

			assert.Equal(t, tt.expectedPort, got)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestParseEnvPath(t *testing.T) {
	home := setHomeEnvHelper(t)
	setParseEnvHelper(t)

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "no env path", input: "/usr/bin/veritas", expected: "/usr/bin/veritas"},
		{
			name:     "home tilde and env path",
			input:    "~/.local/$VERITAS",
			expected: "~/.local/bin/veritas",
		},
		{
			name:     "env prepended path",
			input:    "$HOME/bin/veritas",
			expected: filepath.Join(home, "bin/veritas"),
		},
		{
			name:     "env var in middle of path",
			input:    filepath.Join(home, "$PROJECTS/veritas"),
			expected: filepath.Join(home, "projects/veritas"),
		},
		{
			name:     "env path containing env path",
			input:    "$LOCAL/bin/veritas",
			expected: filepath.Join(home, ".local/bin/veritas"),
		},
		{
			name:     "env does not exist",
			input:    "$UNEXISTING/bin/veritas",
			expected: "$UNEXISTING/bin/veritas",
		},
		{name: "empty path", input: "", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseEnvPath(tt.input)
			assert.Equal(t, tt.expected, got)
		})
	}
}
