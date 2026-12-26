package container

import (
	"encoding/json"
	"io"

	"github.com/codifystudios/podkit/api/types/filters"
)

// CommitOptions configures creating an image from a container.
type CommitOptions struct {
	Repository string
	Tag        string
	Author     string
	// Comment requires Format "docker".
	Comment string
	Changes []string
	// Format is "oci" (default) or "docker".
	Format string
	// Pause stops the container while committing. The server default is true.
	Pause  *bool
	Squash bool
	// Config overrides settings of the new image.
	Config *ImageConfig
	// Progress receives the build output while committing.
	Progress io.Writer
}

// ImageConfig holds the settings of a committed image.
type ImageConfig struct {
	User         string              `json:"User,omitempty"`
	Env          []string            `json:"Env,omitempty"`
	Entrypoint   []string            `json:"Entrypoint,omitempty"`
	Cmd          []string            `json:"Cmd,omitempty"`
	WorkingDir   string              `json:"WorkingDir,omitempty"`
	Labels       map[string]string   `json:"Labels,omitempty"`
	ExposedPorts map[string]struct{} `json:"ExposedPorts,omitempty"`
	Volumes      map[string]struct{} `json:"Volumes,omitempty"`
	StopSignal   string              `json:"StopSignal,omitempty"`
}

// PruneOptions configures the removal of stopped containers.
type PruneOptions struct {
	// Confirm must be true because pruning is destructive.
	Confirm bool
	Filters filters.Args
}

// PruneReport describes one removed container.
type PruneReport struct {
	ID   string
	Size uint64
	// Error is set if the container could not be removed.
	Error string
}

// CheckpointOptions configures a checkpoint. It requires CRIU on the host.
type CheckpointOptions struct {
	Keep           bool
	LeaveRunning   bool
	TCPEstablished bool
	IgnoreRootFS   bool
	FileLocks      bool
	PreCheckpoint  bool
	WithPrevious   bool
	// CreateImage also stores the checkpoint as an image of this name.
	CreateImage string
	// PrintStats adds CRIU statistics to the report.
	PrintStats bool
}

// RestoreOptions configures restoring a checkpoint.
type RestoreOptions struct {
	// Name is used when restoring from an archive or a checkpoint image.
	Name            string
	Keep            bool
	TCPEstablished  bool
	TCPClose        bool
	IgnoreRootFS    bool
	IgnoreVolumes   bool
	IgnoreStaticIP  bool
	IgnoreStaticMAC bool
	FileLocks       bool
	PublishPorts    []string
	Pod             string
	PrintStats      bool
}

// CheckpointReport describes a finished checkpoint or restore.
type CheckpointReport struct {
	ID             string          `json:"Id"`
	CheckpointTime int64           `json:"runtime_checkpoint_duration"`
	RestoreTime    int64           `json:"runtime_restore_duration"`
	CRIUStatistics json.RawMessage `json:"criu_statistics"`
}
