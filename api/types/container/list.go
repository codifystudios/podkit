package container

import "github.com/codifystudios/podkit/api/types/filters"

// ListOptions configures a container list request.
type ListOptions struct {
	// All includes stopped containers.
	All bool

	// Limit limits the number of recently created containers.
	Limit int

	// Size includes container filesystem sizes.
	Size bool

	// Sync synchronizes container state with the OCI runtime.
	Sync bool

	// Filters restricts the returned containers.
	Filters filters.Args
}

// InspectOptions configures reading a container.
type InspectOptions struct {
	// Size also measures the file system, which takes a while.
	Size bool
}

// ExistsOptions configures looking a container up.
type ExistsOptions struct {
	// External also finds containers of other tools, such as Buildah.
	External bool
}
