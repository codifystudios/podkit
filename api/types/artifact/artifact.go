// Package artifact contains the types of the Libpod OCI artifact API.
package artifact

import (
	"time"

	"github.com/codifystudios/podkit/api/types/registry"
)

// Artifact is a stored OCI artifact.
type Artifact struct {
	Name string
	// Digest is empty before Podman 6.1.
	Digest   string
	Manifest Manifest
}

// Manifest is the OCI manifest of an artifact.
type Manifest struct {
	SchemaVersion int               `json:"schemaVersion"`
	MediaType     string            `json:"mediaType"`
	ArtifactType  string            `json:"artifactType"`
	Config        Blob              `json:"config"`
	Layers        []Blob            `json:"layers"`
	Subject       *Blob             `json:"subject"`
	Annotations   map[string]string `json:"annotations"`
}

// Blob describes one piece of content. The file name of a layer is in the
// annotation org.opencontainers.image.title.
type Blob struct {
	MediaType   string            `json:"mediaType"`
	Digest      string            `json:"digest"`
	Size        int64             `json:"size"`
	Annotations map[string]string `json:"annotations"`
}

// AddOptions configures adding a file to an artifact.
type AddOptions struct {
	// Keys must not contain "=".
	Annotations      map[string]string
	ArtifactMIMEType string
	FileMIMEType     string
	// Append adds the file to an existing artifact.
	Append  bool
	Replace bool
}

// RegistryOptions configures pulling and pushing artifacts.
type RegistryOptions struct {
	Auth      *registry.AuthConfig
	TLSVerify *bool
	Retry     *uint
	// RetryDelay is left to the server if zero.
	RetryDelay time.Duration
}

// ExtractOptions selects the content to extract. Without Digest or Title
// every file is extracted.
type ExtractOptions struct {
	Title  string
	Digest string
	// ExcludeTitle names the files by digest.
	ExcludeTitle bool
}

// RemoveOptions configures removing several artifacts.
type RemoveOptions struct {
	Ignore bool
	// All removes every artifact. It requires Confirm and no names.
	All     bool
	Confirm bool
}
