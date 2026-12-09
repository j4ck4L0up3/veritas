package handlers

type Descriptor struct {
	MediaType    string
	Digest       string
	Size         int64
	Urls         []string
	Annotations  map[string]string
	Data         string
	ArtifactType string
}
