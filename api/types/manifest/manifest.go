// Package manifest contains the types of the Libpod manifest list API.
package manifest

import (
	"io"
	"time"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/api/types/registry"
)

// List is a manifest list or OCI image index.
type List struct {
	SchemaVersion int               `json:"schemaVersion"`
	MediaType     string            `json:"mediaType"`
	ArtifactType  string            `json:"artifactType"`
	Manifests     []Descriptor      `json:"manifests"`
	Subject       *Descriptor       `json:"subject"`
	Annotations   map[string]string `json:"annotations"`
}

// Descriptor references one manifest of a list.
type Descriptor struct {
	MediaType    string            `json:"mediaType"`
	Size         int64             `json:"size"`
	Digest       string            `json:"digest"`
	URLs         []string          `json:"urls"`
	Platform     Platform          `json:"platform"`
	Annotations  map[string]string `json:"annotations"`
	ArtifactType string            `json:"artifactType"`
	Data         []byte            `json:"data"`
	Files        []string          `json:"files"`
}

// Platform is what a manifest runs on.
type Platform struct {
	Architecture string   `json:"architecture"`
	OS           string   `json:"os"`
	OSVersion    string   `json:"os.version"`
	OSFeatures   []string `json:"os.features"`
	Variant      string   `json:"variant"`
	Features     []string `json:"features"`
}

// CreateOptions configures a new manifest list.
type CreateOptions struct {
	// Images to add right away. Private registries need Add.
	Images []string
	// All adds every platform of the images that are lists.
	All bool
	// Amend adds to an existing list of the same name.
	Amend       bool
	Annotations map[string]string
}

// RegistryOptions configures access to a registry.
type RegistryOptions struct {
	Auth      *registry.AuthConfig
	TLSVerify *bool
}

// Overrides changes what a list records about its images and itself.
type Overrides struct {
	Annotations      map[string]string `json:"annotations,omitempty"`
	Arch             string            `json:"arch,omitempty"`
	OS               string            `json:"os,omitempty"`
	OSVersion        string            `json:"os_version,omitempty"`
	OSFeatures       []string          `json:"os_features,omitempty"`
	Variant          string            `json:"variant,omitempty"`
	Features         []string          `json:"features,omitempty"`
	IndexAnnotations map[string]string `json:"index_annotations,omitempty"`
	Subject          string            `json:"subject,omitempty"`
}

// AddOptions configures adding images to a list.
type AddOptions struct {
	Overrides
	RegistryOptions
	// All adds every platform of an image that is itself a list.
	All bool
}

// File is uploaded into a list as part of an artifact.
type File struct {
	Name    string
	Content io.Reader
}

// ArtifactOptions configures adding files to a list as an artifact.
type ArtifactOptions struct {
	Overrides
	// Type is the artifact type. Nil uses the server default.
	Type                *string
	LayerType           string
	ConfigType          string
	Config              string
	ExcludeTitles       bool
	ArtifactAnnotations map[string]string
	ArtifactSubject     string
}

// Report describes the outcome of a change to a list.
type Report struct {
	ID     string
	Images []string
	Files  []string
}

// PushOptions configures pushing a list.
type PushOptions struct {
	RegistryOptions
	// All also pushes the images of the list. Without it only the list is
	// pushed, which a registry rejects if it lacks the images.
	All                    bool
	Format                 image.ManifestFormat
	CompressionFormat      image.CompressionFormat
	CompressionLevel       *int
	ForceCompressionFormat *bool
	AddCompression         []string
	RemoveSignatures       bool
	Retry                  *uint64
	RetryDelay             time.Duration
	// Progress receives the output while pushing.
	Progress io.Writer
}

// RemoveOptions configures deleting a list.
type RemoveOptions struct {
	// Ignore suppresses the error for a missing list.
	Ignore bool
}

// RemoveReport lists what deleting a list removed.
type RemoveReport struct {
	Deleted  []string
	Untagged []string
	Errors   []string
}
