package pod

// StopOptions configures stopping a pod.
type StopOptions struct {
	// Timeout in seconds before the containers are killed. Nil and zero use
	// the timeout of each container.
	Timeout *uint
}

// KillOptions configures signalling the containers of a pod.
type KillOptions struct {
	// Signal is a name or number. Empty sends SIGKILL.
	Signal string
}

// RemoveOptions configures removing a pod.
type RemoveOptions struct {
	// Force removes a pod with running containers.
	Force   bool
	Timeout *uint
}

// RemoveReport lists what was removed with a pod.
type RemoveReport struct {
	ID         string
	Containers []string
}

// PruneOptions configures removing all stopped pods.
type PruneOptions struct {
	// Confirm must be true because pruning is destructive.
	Confirm bool
}

// PruneReport describes one removed pod.
type PruneReport struct {
	ID string
	// Error is set if the pod could not be removed.
	Error string
}

// TopOptions configures a process listing of a pod.
type TopOptions struct {
	// Descriptors selects the columns. Empty uses the server defaults.
	Descriptors []string
	// Delay in seconds between the results of TopStream.
	Delay int
}

// StatsOptions selects the pods to measure. Without Pods or All, every
// running pod is measured.
type StatsOptions struct {
	Pods []string
	All  bool
	// Delay in seconds between the results of StatsStream.
	Delay int
}

// Usage is the resource usage of one container in a pod, formatted by
// Podman.
type Usage struct {
	Pod      string
	CID      string
	Name     string
	CPU      string
	Mem      string
	MemUsage string
	// MemUsageBytes is the usage and limit in bytes, such as "1 / 4".
	MemUsageBytes string
	NetIO         string
	BlockIO       string
	PIDS          string
}
