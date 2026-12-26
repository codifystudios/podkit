package system

import (
	"time"

	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/registry"
)

// DiskUsage lists the space used by images, containers and volumes.
type DiskUsage struct {
	ImagesSize int64
	Images     []ImageUsage
	Containers []ContainerUsage
	Volumes    []VolumeUsage
}

// ImageUsage is the space used by one image.
type ImageUsage struct {
	Repository string
	Tag        string
	ImageID    string
	Created    time.Time
	Size       int64
	SharedSize int64
	UniqueSize int64
	Containers int
}

// ContainerUsage is the space used by one container.
type ContainerUsage struct {
	ContainerID  string
	Image        string
	Command      []string
	LocalVolumes int
	Size         int64
	RWSize       int64
	Created      time.Time
	Status       string
	Names        string
}

// VolumeUsage is the space used by one volume.
type VolumeUsage struct {
	VolumeName      string
	Links           int
	Size            int64
	ReclaimableSize int64
}

// CheckOptions configures a storage consistency check.
type CheckOptions struct {
	Quick bool

	// Repair removes damaged images.
	Repair bool
	// RepairLossy also removes damaged containers.
	RepairLossy bool
	// Confirm must be true when Repair or RepairLossy is set.
	Confirm bool

	UnreferencedLayerMaxAge time.Duration
}

// CheckReport lists detected and removed storage objects by ID.
type CheckReport struct {
	Errors            bool
	Layers            map[string][]string
	ROLayers          map[string][]string
	RemovedLayers     []string
	Images            map[string][]string
	ROImages          map[string][]string
	RemovedImages     map[string][]string
	Containers        map[string][]string
	RemovedContainers map[string]string
}

// PruneOptions configures the removal of unused data.
type PruneOptions struct {
	// Confirm must be true because stopped containers, unused networks and
	// dangling images are deleted.
	Confirm bool

	// All removes every unused image, not only dangling ones.
	All bool
	// Volumes also deletes unused volumes and their data.
	Volumes  bool
	External bool
	Build    bool
	Filters  filters.Args
}

// PruneReport lists everything that was removed.
type PruneReport struct {
	Pods           []PrunedResource
	Containers     []PrunedResource
	Images         []PrunedResource
	Networks       []PrunedResource
	Volumes        []PrunedResource
	ReclaimedSpace uint64
}

// PrunedResource is one removed object.
type PrunedResource struct {
	ID   string
	Size uint64
	// Error is set if the object could not be removed.
	Error string
}

// AutoUpdateOptions configures updates of containers labeled for auto-update.
type AutoUpdateOptions struct {
	// Confirm must be true unless DryRun is set.
	Confirm bool
	DryRun  bool

	// Rollback restores the previous image if an update fails.
	// The server default is true.
	Rollback    *bool
	TLSVerify   *bool
	AuthConfigs registry.AuthConfigs
	Filters     filters.Args
}

// AutoUpdateReport is the result for one container.
type AutoUpdateReport struct {
	ContainerID   string
	ContainerName string
	ImageName     string
	Policy        string
	SystemdUnit   string
	// Updated is "true", "false", "pending" or "failed".
	Updated string
}
