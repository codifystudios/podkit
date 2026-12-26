package pod

import (
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
)

// ListOptions selects the pods to list.
type ListOptions struct {
	Filters filters.Args
}

// Summary describes a pod in a list.
type Summary struct {
	ID         string `json:"Id"`
	Name       string
	Status     string
	Created    time.Time
	InfraID    string `json:"InfraId"`
	Namespace  string
	Cgroup     string
	Networks   []string
	Labels     map[string]string
	Containers []SummaryContainer
}

// SummaryContainer describes a container in a pod list.
type SummaryContainer struct {
	ID           string `json:"Id"`
	Name         string `json:"Names"`
	Status       string
	RestartCount uint
}

// Details is the full state of a pod.
type Details struct {
	ID               string `json:"Id"`
	Name             string
	Namespace        string
	Created          time.Time
	State            string
	Hostname         string
	Labels           map[string]string
	CreateCommand    []string
	ExitPolicy       string
	RestartPolicy    string
	CreateCgroup     bool
	CgroupParent     string
	CgroupPath       string
	CreateInfra      bool
	InfraContainerID string
	InfraConfig      *InfraConfig
	SharedNamespaces []string
	NumContainers    uint
	Containers       []Member
	LockNumber       uint32
	SecurityOpts     []string `json:"security_opt"`
	// Podman reports the resource limits only if a CPU limit is set.
	MemoryLimit    uint64   `json:"memory_limit"`
	MemorySwap     uint64   `json:"memory_swap"`
	CPUPeriod      uint64   `json:"cpu_period"`
	CPUQuota       int64    `json:"cpu_quota"`
	CPUShares      uint64   `json:"cpu_shares"`
	CPUSetCPUs     string   `json:"cpuset_cpus"`
	CPUSetMems     string   `json:"cpuset_mems"`
	VolumesFrom    []string `json:"volumes_from"`
	Mounts         []container.Mount
	Devices        []Device
	DeviceReadBps  []ThrottleDevice `json:"device_read_bps"`
	DeviceWriteBps []ThrottleDevice `json:"device_write_bps"`
	BlkioWeight    uint64           `json:"blkio_weight"`
	WeightDevices  []WeightDevice   `json:"blkio_weight_device"`
}

// Member is a container of a pod.
type Member struct {
	ID    string `json:"Id"`
	Name  string
	State string
}

// InfraConfig describes the container holding the shared namespaces.
type InfraConfig struct {
	PortBindings       map[string][]HostPort
	HostNetwork        bool
	StaticIP           string
	StaticMAC          string
	Networks           []string
	NetworkOptions     map[string][]string
	DNSServers         []string `json:"DNSServer"`
	DNSSearch          []string
	DNSOptions         []string `json:"DNSOption"`
	HostAdd            []string
	HostsFile          string
	NoManageResolvConf bool
	NoManageHostname   bool
	NoManageHosts      bool
	PidNS              string `json:"pid_ns"`
	UserNS             string `json:"userns"`
	UtsNS              string `json:"uts_ns"`
	CPUPeriod          uint64 `json:"cpu_period"`
	CPUQuota           int64  `json:"cpu_quota"`
	CPUSetCPUs         string `json:"cpuset_cpus"`
}

// HostPort is one host side of a published port.
type HostPort struct {
	HostIP   string `json:"HostIp"`
	HostPort string
}

// Device is a host device available in the pod.
type Device struct {
	PathOnHost        string
	PathInContainer   string
	CgroupPermissions string
}

// ThrottleDevice limits the transfer rate of a device.
type ThrottleDevice struct {
	Path string
	Rate uint64
}

// WeightDevice sets the I/O priority of a device.
type WeightDevice struct {
	Path   string
	Weight uint16
}
