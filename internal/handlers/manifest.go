package handlers

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	schemaVersion        = 2
	restrictedNameMaxLen = 126
)

var (
	ErrNoSchemaVersion          = errors.New("manifest error: no schema version provided")
	ErrInvalidSchemaVersion     = errors.New("manifest error: invalid schema version")
	ErrNoManifestMediaType      = errors.New("manifest error: no manifest media type provided")
	ErrInvalidManifestMediaType = errors.New("manifest error: invalid manifest media type")

	validManifestMediaTypes = map[string]struct{}{
		"application/vnd.docker.distribution.manifest.list.v2+json": {},
		"application/vnd.docker.distribution.manifest.v2+json":      {},
		"application/vnd.oci.image.manifest.v1+json":                {},
		"application/vnd.oci.image.index.v1+json":                   {},
	}
)

type ImageManifest struct {
	SchemaVersion int
	MediaType     string
	ArtifactType  string
	Config        Descriptor
	Layers        []Descriptor
	Subject       Descriptor
	Annotations   map[string]string
}

func validateSchemaVersion(version string) error {
	if version == "" {
		return ErrNoSchemaVersion
	}

	v, err := strconv.Atoi(version)
	if err != nil {
		return err
	}

	if v != schemaVersion {
		return ErrInvalidSchemaVersion
	}

	return nil
}

func validateManifestMediaType(mediaType string) error {
	if mediaType == "" {
		return ErrNoManifestMediaType
	}

	_, exists := validManifestMediaTypes[mediaType]
	if !exists {
		return ErrInvalidManifestMediaType
	}

	return nil
}

// validates media type based on RFC 6838 naming requirements
func validRFCMediaType(mediaType string) bool {
	if !strings.Contains(mediaType, "/") {
		return false
	}

	if strings.Count(mediaType, "/") > 1 {
		return false
	}

	if strings.Contains(mediaType, " ") {
		return false
	}

	if !isValidFirstChar(mediaType) {
		return false
	}

	for _, c := range []byte(mediaType) {
		if !isValidSymbol(c) || !isAlnum(c) {
			return false
		}
	}

	return true
}

func isValidFirstChar(s string) bool {
	parts := strings.SplitN(s, "/", 2)
	mtype := parts[0]
	subtype := parts[1]

	if !isAlnum(mtype[0]) && !isAlnum(subtype[0]) {
		return false
	}

	if len(mtype) > restrictedNameMaxLen || len(subtype) > restrictedNameMaxLen {
		return false
	}

	return true
}

// ASCII check
func isDigit(c byte) bool { return '0' <= c && c <= '9' }
func isLower(c byte) bool { return 'a' <= c && c <= 'z' }
func isUpper(c byte) bool { return 'A' <= c && c <= 'Z' }
func isAlnum(c byte) bool { return isDigit(c) || isLower(c) || isUpper(c) }

func isValidSymbol(c byte) bool {
	valid := c == '!' || c == '#' || c == '$' || c == '&' || c == '-' || c == '^' || c == '_' ||
		c == '.' ||
		c == '+'
	return valid
}
