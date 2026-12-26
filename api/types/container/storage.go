package container

// OverlayVolume mounts a host directory with a temporary writable layer.
type OverlayVolume struct {
	Source      string   `json:"source"`
	Destination string   `json:"destination"`
	Options     []string `json:"options,omitempty"`
}

// ImageVolume mounts the filesystem of an image.
type ImageVolume struct {
	Source      string `json:"Source"`
	Destination string `json:"Destination"`
	ReadWrite   bool   `json:"ReadWrite,omitempty"`
	SubPath     string `json:"subPath,omitempty"`
}

// IDMappings configures the user namespace mappings.
type IDMappings struct {
	HostUIDMapping bool
	HostGIDMapping bool
	UIDMap         []IDMap
	GIDMap         []IDMap
	// AutoUserNs picks a free ID range, tuned by AutoUserNsOpts.
	AutoUserNs     bool
	AutoUserNsOpts AutoUserNsOptions
}

// AutoUserNsOptions tunes an automatic user namespace.
type AutoUserNsOptions struct {
	Size                  uint32
	InitialSize           uint32
	PasswdFile            string
	GroupFile             string
	AdditionalUIDMappings []IDMap
	AdditionalGIDMappings []IDMap
}

// IDMap maps a range of IDs.
type IDMap struct {
	ContainerID int `json:"container_id"`
	HostID      int `json:"host_id"`
	Size        int `json:"size"`
}

// ArtifactVolume mounts the files of an artifact.
type ArtifactVolume struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Digest      string `json:"digest,omitempty"`
	Title       string `json:"title,omitempty"`
}
