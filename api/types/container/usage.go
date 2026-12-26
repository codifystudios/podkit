package container

import "time"

// Usage is a resource usage sample of a single container.
type Usage struct {
	Read    time.Time `json:"read"`
	PreRead time.Time `json:"preread"`
	Name    string    `json:"name"`
	ID      string    `json:"Id"`

	CPUStats    CPUUsage `json:"cpu_stats"`
	PreCPUStats CPUUsage `json:"precpu_stats"`

	MemoryStats struct {
		Usage uint64            `json:"usage"`
		Limit uint64            `json:"limit"`
		Stats map[string]uint64 `json:"stats"`
	} `json:"memory_stats"`
	PidsStats struct {
		Current uint64 `json:"current"`
		Limit   uint64 `json:"limit"`
	} `json:"pids_stats"`
	BlkioStats struct {
		Bytes []BlockIO `json:"io_service_bytes_recursive"`
	} `json:"blkio_stats"`
	Networks map[string]struct {
		RxBytes   uint64 `json:"rx_bytes"`
		RxPackets uint64 `json:"rx_packets"`
		TxBytes   uint64 `json:"tx_bytes"`
		TxPackets uint64 `json:"tx_packets"`
	} `json:"networks"`
}

// CPUUsage is the processor time of a container at one point in time.
type CPUUsage struct {
	CPUUsage struct {
		TotalUsage  uint64 `json:"total_usage"`
		KernelUsage uint64 `json:"usage_in_kernelmode"`
		UserUsage   uint64 `json:"usage_in_usermode"`
	} `json:"cpu_usage"`
	SystemUsage uint64 `json:"system_cpu_usage"`
	OnlineCPUs  uint32 `json:"online_cpus"`
	// Percent is the CPU usage computed by Podman.
	Percent float64 `json:"cpu"`
}

// BlockIO is one block device counter.
type BlockIO struct {
	Major uint64 `json:"major"`
	Minor uint64 `json:"minor"`
	Op    string `json:"op"`
	Value uint64 `json:"value"`
}

// UsageOptions configures reading the usage of one container.
type UsageOptions struct {
	Stream bool
	// OneShot returns without waiting for a second reading, so the CPU
	// percentage and PreCPUStats stay empty. It excludes Stream.
	OneShot bool
}
