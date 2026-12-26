package image

// ChangesType selects the layers a change list compares.
type ChangesType string

// What Changes compares.
const (
	ChangesAll       ChangesType = "all"
	ChangesContainer ChangesType = "container"
	ChangesImage     ChangesType = "image"
)

// ChangesOptions configures listing filesystem changes.
type ChangesOptions struct {
	// Parent is the layer to compare with. Empty means the parent layer.
	Parent string
	Type   ChangesType
}

// TreeOptions configures the layer tree.
type TreeOptions struct {
	// WhatRequires lists the images built on top instead.
	WhatRequires bool
}

// ImportOptions configures creating an image from a filesystem archive.
type ImportOptions struct {
	// URL is fetched by the server instead of uploading an archive.
	URL       string
	Reference string
	// Changes are Containerfile instructions such as `CMD /bin/sh`.
	Changes      []string
	Message      string
	OS           string
	Architecture string
	Variant      string
}

// RemoveManyOptions configures removing several images.
type RemoveManyOptions struct {
	// All removes every image. It requires Confirm and no names.
	All     bool
	Confirm bool
	// Force also removes containers that use the images.
	Force          bool
	Ignore         bool
	LookupManifest bool
	// NoPrune keeps dangling parent images.
	NoPrune bool
}

// ScpOptions configures copying an image between Podman hosts.
type ScpOptions struct {
	// Destination is a connection known to the server, such as "user@host::".
	Destination       string
	CompressionFormat CompressionFormat
	CompressionLevel  *int
	Quiet             bool
}
