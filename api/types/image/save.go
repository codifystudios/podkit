package image

// SaveFormat identifies an image export format.
type SaveFormat string

// The formats of saved images.
const (
	SaveFormatOCIArchive      SaveFormat = "oci-archive"
	SaveFormatDockerArchive   SaveFormat = "docker-archive"
	SaveFormatOCIDirectory    SaveFormat = "oci-dir"
	SaveFormatDockerDirectory SaveFormat = "docker-dir"
)

// SaveOptions configures the export of a locally stored image.
type SaveOptions struct {
	// Format selects the export format.
	// An empty value leaves the default to the server.
	Format SaveFormat

	// Compress lets the server compress the layers.
	Compress bool
}

// SaveManyOptions configures the export of multiple images.
type SaveManyOptions struct {
	SaveOptions

	// OCIAcceptUncompressedLayers allows uncompressed OCI layers.
	OCIAcceptUncompressedLayers bool
}
