// Package volume contains the types of the volume API.
package volume

import (
	"time"

	"github.com/codifystudios/podkit/api/types/filters"
)

// Volume describes a Podman volume.
type Volume struct {
	Name       string            `json:"Name"`
	Driver     string            `json:"Driver"`
	Mountpoint string            `json:"Mountpoint"`
	CreatedAt  time.Time         `json:"CreatedAt"`
	Status     map[string]any    `json:"Status,omitempty"`
	Labels     map[string]string `json:"Labels"`
	Scope      string            `json:"Scope"`
	Options    map[string]string `json:"Options"`
	UID        int               `json:"UID,omitempty"`
	GID        int               `json:"GID,omitempty"`
	Anonymous  bool              `json:"Anonymous,omitempty"`
	MountCount uint              `json:"MountCount"`
}

// CreateOptions configures a new volume.
type CreateOptions struct {
	// Name of the volume. An empty name creates an anonymous volume.
	Name    string            `json:"Name,omitempty"`
	Driver  string            `json:"Driver,omitempty"`
	Labels  map[string]string `json:"Labels,omitempty"`
	Options map[string]string `json:"Options,omitempty"`
	UID     *int              `json:"UID,omitempty"`
	GID     *int              `json:"GID,omitempty"`

	// IgnoreIfExists returns the existing volume instead of an error.
	IgnoreIfExists bool `json:"IgnoreIfExists,omitempty"`
}

// ListOptions configures volume listing.
type ListOptions struct {
	Filters filters.Args
}

// RemoveOptions configures volume removal.
type RemoveOptions struct {
	// Force also removes containers using the volume.
	Force bool
	// Timeout is the number of seconds to wait when stopping those containers.
	Timeout *uint64
}

// PruneOptions configures the removal of unused volumes.
type PruneOptions struct {
	// Confirm must be true because pruning deletes data.
	Confirm bool

	// Filters restricts the selection. Without the filter all=true only
	// unused anonymous volumes are removed.
	Filters filters.Args

	// DryRun reports what would be removed without removing it.
	DryRun bool
}

// PruneReport describes one pruned volume.
type PruneReport struct {
	ID   string
	Size uint64
	// Error is set if the volume could not be removed.
	Error string
}
