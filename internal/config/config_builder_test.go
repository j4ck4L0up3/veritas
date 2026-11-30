package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func setParseEnvHelper(t *testing.T) {
	t.Helper()
	err := os.Setenv("HOME2", "/home/user")
	assert.NoError(t, err)

	err = os.Setenv("LOCAL", "$HOME2/.local")
	assert.NoError(t, err)

	err = os.Setenv("PROJECTS", "projects")
	assert.NoError(t, err)

	err = os.Setenv("VERITAS", "bin/veritas")
	assert.NoError(t, err)
}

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
			input:    "$HOME2/bin/veritas",
			expected: "/home/user/bin/veritas",
		},
		{
			name:     "env var in middle of path",
			input:    "/home/user/$PROJECTS/veritas",
			expected: "/home/user/projects/veritas",
		},
		{
			name:     "env path containing env path",
			input:    "$LOCAL/bin/veritas",
			expected: "/home/user/.local/bin/veritas",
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

	t.Cleanup(func() {
		err := os.Unsetenv("HOME2")
		assert.NoError(t, err)

		err = os.Unsetenv("LOCAL")
		assert.NoError(t, err)

		err = os.Unsetenv("VERITAS")
		assert.NoError(t, err)

		err = os.Unsetenv("PROJECTS")
		assert.NoError(t, err)
	})
}
