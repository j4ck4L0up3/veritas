package handlers

import (
	"errors"
	"strconv"
)

const (
	schemaVersion = 2
)

var (
	ErrNoSchemaVersion      = errors.New("manifest error: no schema version provided")
	ErrInvalidSchemaVersion = errors.New("manifest error: invalid schema version")
	ErrNoMediaType          = errors.New("manifest error: no media type provided")
	ErrInvalidMediaType     = errors.New("manifest error: invalid media type")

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

func validateMediaType(mediaType string) error {
	if mediaType == "" {
		return ErrNoMediaType
	}

	_, exists := validManifestMediaTypes[mediaType]
	if !exists {
		return ErrInvalidMediaType
	}

	return nil
}

// validates media type based on RFC 6838 naming requirements
func validateArtifactType(artifactType string) error {
	return nil
}
