// Package pod contains the types of the Libpod pod API.
package pod

import "github.com/codifystudios/podkit/api/types/container"

// CreateSpec describes a new pod. Containers join it through
// container.CreateSpec.Pod.
type CreateSpec struct {
	Name     string            `json:"name,omitempty"`
	Hostname string            `json:"hostname,omitempty"`
	Labels   map[string]string `json:"labels,omitempty"`

	// ExitPolicy is "continue" or "stop".
	ExitPolicy     string `json:"exit_policy,omitempty"`
	RestartPolicy  string `json:"restart_policy,omitempty"`
	RestartRetries *uint  `json:"restart_tries,omitempty"`

	// NoInfra creates a pod without the container that holds the shared
	// namespaces. Most network settings then have no effect.
	NoInfra            bool     `json:"no_infra,omitempty"`
	InfraName          string   `json:"infra_name,omitempty"`
	InfraImage         string   `json:"infra_image,omitempty"`
	InfraCommand       []string `json:"infra_command,omitempty"`
	InfraConmonPidFile string   `json:"infra_conmon_pid_file,omitempty"`

	// SharedNamespaces lists namespaces such as "ipc", "net" and "uts".
	SharedNamespaces []string             `json:"shared_namespaces,omitempty"`
	ShareParent      *bool                `json:"share_parent,omitempty"`
	IpcNS            *container.Namespace `json:"ipcns,omitempty"`
	PidNS            *container.Namespace `json:"pidns,omitempty"`
	UserNS           *container.Namespace `json:"userns,omitempty"`
	UtsNS            *container.Namespace `json:"utsns,omitempty"`
	IDMappings       *IDMappings          `json:"idmappings,omitempty"`

	NetNS              *container.Namespace                `json:"netns,omitempty"`
	Networks           map[string]container.NetworkOptions `json:"Networks,omitempty"`
	NetworkOptions     map[string][]string                 `json:"network_options,omitempty"`
	PortMappings       []container.PortMapping             `json:"portmappings,omitempty"`
	DNSServers         []string                            `json:"dns_server,omitempty"`
	DNSSearch          []string                            `json:"dns_search,omitempty"`
	DNSOptions         []string                            `json:"dns_option,omitempty"`
	HostAdd            []string                            `json:"hostadd,omitempty"`
	HostsFile          string                              `json:"hostsFile,omitempty"`
	NoManageResolvConf bool                                `json:"no_manage_resolv_conf,omitempty"`
	NoManageHostname   bool                                `json:"no_manage_hostname,omitempty"`
	NoManageHosts      bool                                `json:"no_manage_hosts,omitempty"`

	CgroupParent   string                    `json:"cgroup_parent,omitempty"`
	ResourceLimits *container.ResourceLimits `json:"resource_limits,omitempty"`
	Sysctl         map[string]string         `json:"sysctl,omitempty"`
	Devices        []string                  `json:"pod_devices,omitempty"`
	SecurityOpt    []string                  `json:"security_opt,omitempty"`

	Mounts         []container.MountSpec   `json:"mounts,omitempty"`
	Volumes        []container.NamedVolume `json:"volumes,omitempty"`
	OverlayVolumes []OverlayVolume         `json:"overlay_volumes,omitempty"`
	ImageVolumes   []ImageVolume           `json:"image_volumes,omitempty"`
	VolumesFrom    []string                `json:"volumes_from,omitempty"`
	ShmSize        *int64                  `json:"shm_size,omitempty"`
	ShmSizeSystemd *int64                  `json:"shm_size_systemd,omitempty"`

	ServiceContainerID string   `json:"serviceContainerID,omitempty"`
	CreateCommand      []string `json:"pod_create_command,omitempty"`
}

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
