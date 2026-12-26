package container

// ResourceLimits defines container resource constraints.
type ResourceLimits struct {
	CPU    *CPUResources    `json:"cpu,omitempty"`
	Memory *MemoryResources `json:"memory,omitempty"`
	Pids   *PidsResources   `json:"pids,omitempty"`

	BlockIO        *BlockIOResources    `json:"blockIO,omitempty"`
	HugepageLimits []HugepageLimit      `json:"hugepageLimits,omitempty"`
	Network        *NetworkResources    `json:"network,omitempty"`
	Rdma           map[string]RdmaLimit `json:"rdma,omitempty"`
	Devices        []DeviceRule         `json:"devices,omitempty"`
	// Unified sets cgroup v2 files directly.
	Unified map[string]string `json:"unified,omitempty"`
}

// CPUResources defines CPU resource constraints.
type CPUResources struct {
	Shares *uint64 `json:"shares,omitempty"`
	Quota  *int64  `json:"quota,omitempty"`
	Period *uint64 `json:"period,omitempty"`

	Cpus string `json:"cpus,omitempty"`
	Mems string `json:"mems,omitempty"`

	Burst           *uint64 `json:"burst,omitempty"`
	RealtimeRuntime *int64  `json:"realtimeRuntime,omitempty"`
	RealtimePeriod  *uint64 `json:"realtimePeriod,omitempty"`
	Idle            *int64  `json:"idle,omitempty"`
}

// MemoryResources defines memory resource constraints.
type MemoryResources struct {
	Limit       *int64 `json:"limit,omitempty"`
	Reservation *int64 `json:"reservation,omitempty"`
	Swap        *int64 `json:"swap,omitempty"`

	Kernel            *int64  `json:"kernel,omitempty"`
	KernelTCP         *int64  `json:"kernelTCP,omitempty"`
	Swappiness        *uint64 `json:"swappiness,omitempty"`
	DisableOOMKiller  *bool   `json:"disableOOMKiller,omitempty"`
	UseHierarchy      *bool   `json:"useHierarchy,omitempty"`
	CheckBeforeUpdate *bool   `json:"checkBeforeUpdate,omitempty"`
}

// PidsResources defines process count constraints.
type PidsResources struct {
	Limit int64 `json:"limit"`
}

// BlockIOResources limits block device access.
type BlockIOResources struct {
	Weight       *uint16          `json:"weight,omitempty"`
	LeafWeight   *uint16          `json:"leafWeight,omitempty"`
	WeightDevice []DeviceWeight   `json:"weightDevice,omitempty"`
	ReadBps      []DeviceThrottle `json:"throttleReadBpsDevice,omitempty"`
	WriteBps     []DeviceThrottle `json:"throttleWriteBpsDevice,omitempty"`
	ReadIOPS     []DeviceThrottle `json:"throttleReadIOPSDevice,omitempty"`
	WriteIOPS    []DeviceThrottle `json:"throttleWriteIOPSDevice,omitempty"`
}

// DeviceWeight sets the I/O weight of a device.
type DeviceWeight struct {
	Major      int64   `json:"major"`
	Minor      int64   `json:"minor"`
	Weight     *uint16 `json:"weight,omitempty"`
	LeafWeight *uint16 `json:"leafWeight,omitempty"`
}

// DeviceThrottle limits the I/O rate of a device.
type DeviceThrottle struct {
	Major int64  `json:"major"`
	Minor int64  `json:"minor"`
	Rate  uint64 `json:"rate"`
}

// HugepageLimit limits huge pages of one size, such as "2MB".
type HugepageLimit struct {
	PageSize string `json:"pageSize"`
	Limit    uint64 `json:"limit"`
}

// NetworkResources classifies and prioritizes network traffic.
type NetworkResources struct {
	ClassID    *uint32             `json:"classID,omitempty"`
	Priorities []InterfacePriority `json:"priorities,omitempty"`
}

// InterfacePriority is the traffic priority on one interface.
type InterfacePriority struct {
	Name     string `json:"name"`
	Priority uint32 `json:"priority"`
}

// RdmaLimit limits the RDMA resources of a device.
type RdmaLimit struct {
	HCAHandles *uint32 `json:"hcaHandles,omitempty"`
	HCAObjects *uint32 `json:"hcaObjects,omitempty"`
}

// DeviceRule allows or denies access to devices.
type DeviceRule struct {
	Allow  bool   `json:"allow"`
	Type   string `json:"type,omitempty"`
	Major  *int64 `json:"major,omitempty"`
	Minor  *int64 `json:"minor,omitempty"`
	Access string `json:"access,omitempty"`
}
