package handlers

import (
	"github.com/stretchr/testify/assert"
	"strconv"
	"testing"
)

func TestValidateSchemaVersion(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected error
	}{
		{name: "valid version", input: "2", expected: nil},
		{name: "no schema version", input: "", expected: ErrNoSchemaVersion},
		{name: "invalid schema version", input: "1", expected: ErrInvalidSchemaVersion},
		{name: "non-integer schema version", input: "hi", expected: strconv.ErrSyntax},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, validateSchemaVersion(tt.input))
	}
}

func TestValidateMediaType(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected error
	}{
		{
			name:     "valid media type",
			input:    "application/vnd.docker.distribution.manifest.list.v2+json",
			expected: nil,
		},
		{
			name:     "no media type",
			input:    "",
			expected: ErrNoManifestMediaType,
		},
		{
			name:     "invalid media type",
			input:    "invalid/media-type",
			expected: ErrInvalidManifestMediaType,
		},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, validateManifestMediaType(tt.input))
	}
}
