// Package system contains the types of the system API.
package system

// Info describes the Podman host and its storage.
type Info struct {
	Host    Host    `json:"host"`
	Store   Store   `json:"store"`
	Version Version `json:"version"`
	Plugins Plugins `json:"plugins"`

	// Registries holds the registry configuration keyed by name.
	Registries map[string]any `json:"registries"`
}

// Host describes the machine running Podman.
type Host struct {
	Arch           string       `json:"arch"`
	OS             string       `json:"os"`
	Kernel         string       `json:"kernel"`
	Hostname       string       `json:"hostname"`
	Distribution   Distribution `json:"distribution"`
	CPUs           int          `json:"cpus"`
	CPUUtilization *CPUUsage    `json:"cpuUtilization"`
	MemTotal       int64        `json:"memTotal"`
	MemFree        int64        `json:"memFree"`
	MemAvailable   int64        `json:"memAvailable"`
	SwapTotal      int64        `json:"swapTotal"`
	SwapFree       int64        `json:"swapFree"`
	Uptime         string       `json:"uptime"`
	CgroupManager  string       `json:"cgroupManager"`
	CgroupVersion  string       `json:"cgroupVersion"`
	NetworkBackend string       `json:"networkBackend"`
	LogDriver      string       `json:"logDriver"`
	EventLogger    string       `json:"eventLogger"`
	OCIRuntime     *Component   `json:"ociRuntime"`
	Conmon         *Component   `json:"conmon"`
	Security       Security     `json:"security"`

	BuildahVersion        string         `json:"buildahVersion"`
	CgroupControllers     []string       `json:"cgroupControllers"`
	CDISpecDirs           []string       `json:"cdiSpecDirs"`
	DiscoveredDevices     []Device       `json:"discoveredDevices"`
	DatabaseBackend       string         `json:"databaseBackend"`
	FreeLocks             *uint32        `json:"freeLocks"`
	IDMappings            IDMappings     `json:"idMappings"`
	NetworkBackendInfo    NetworkBackend `json:"networkBackendInfo"`
	RemoteSocket          *RemoteSocket  `json:"remoteSocket"`
	RootlessNetworkCmd    string         `json:"rootlessNetworkCmd"`
	RootlessPortForwarder string         `json:"rootlessPortForwarder"`
	Pasta                 Pasta          `json:"pasta"`
	RuntimeInfo           map[string]any `json:"runtimeInfo"`
	ServiceIsRemote       bool           `json:"serviceIsRemote"`
	Variant               string         `json:"variant"`
	Linkmode              string         `json:"linkmode"`
	EmulatedArchitectures []string       `json:"emulatedArchitectures"`
}

// Distribution identifies the host operating system.
type Distribution struct {
	Distribution string `json:"distribution"`
	Version      string `json:"version"`
	Codename     string `json:"codename,omitempty"`
	Variant      string `json:"variant,omitempty"`
}

// CPUUsage holds CPU utilization in percent.
type CPUUsage struct {
	User   float64 `json:"userPercent"`
	System float64 `json:"systemPercent"`
	Idle   float64 `json:"idlePercent"`
}

// Component is an external program used by Podman.
type Component struct {
	Name    string `json:"name,omitempty"`
	Package string `json:"package"`
	Path    string `json:"path"`
	Version string `json:"version"`
	// Features is set for the OCI runtime since Podman 6.2.
	Features string `json:"features,omitempty"`
}

// Security lists the security features of the host.
type Security struct {
	Rootless bool `json:"rootless"`
	Seccomp  bool `json:"seccompEnabled"`
	AppArmor bool `json:"apparmorEnabled"`
	SELinux  bool `json:"selinuxEnabled"`

	Capabilities       string `json:"capabilities"`
	SeccompProfilePath string `json:"seccompProfilePath"`
}

// Store describes container and image storage.
type Store struct {
	Containers ContainerCounts `json:"containerStore"`
	Images     ImageCounts     `json:"imageStore"`
	Driver     string          `json:"graphDriverName"`
	Root       string          `json:"graphRoot"`
	RunRoot    string          `json:"runRoot"`
	VolumePath string          `json:"volumePath"`
	Allocated  uint64          `json:"graphRootAllocated"`
	Used       uint64          `json:"graphRootUsed"`

	GraphOptions    map[string]any    `json:"graphOptions"`
	GraphStatus     map[string]string `json:"graphStatus"`
	ImageCopyTmpDir string            `json:"imageCopyTmpDir"`
	TransientStore  bool              `json:"transientStore"`
}

// ContainerCounts counts containers by state.
type ContainerCounts struct {
	Number  int `json:"number"`
	Running int `json:"running"`
	Paused  int `json:"paused"`
	Stopped int `json:"stopped"`
}

// ImageCounts counts stored images.
type ImageCounts struct {
	Number int `json:"number"`
}

// Plugins lists the available drivers.
type Plugins struct {
	Volume  []string `json:"volume"`
	Network []string `json:"network"`
	Log     []string `json:"log"`

	Authorization []string `json:"authorization"`
}

// Version is the version reported as part of Info.
type Version struct {
	APIVersion  string
	Version     string
	GoVersion   string
	GitCommit   string
	BuildOrigin string
	BuiltTime   string
	Built       int64
	OsArch      string
	Os          string
}

// Device is a device known to the container runtime.
type Device struct {
	Source string `json:"source"`
	ID     string `json:"id"`
}

// IDMappings lists the user and group ID ranges of the service.
type IDMappings struct {
	UIDMap []IDMap `json:"uidmap"`
	GIDMap []IDMap `json:"gidmap"`
}

// IDMap maps a range of IDs.
type IDMap struct {
	ContainerID int `json:"container_id"`
	HostID      int `json:"host_id"`
	Size        int `json:"size"`
}

// NetworkBackend describes the network stack.
type NetworkBackend struct {
	Backend        string `json:"backend"`
	Version        string `json:"version"`
	Package        string `json:"package"`
	Path           string `json:"path"`
	DefaultNetwork string `json:"defaultNetwork"`
	DNS            struct {
		Version string `json:"version"`
		Package string `json:"package"`
		Path    string `json:"path"`
	} `json:"dns"`
}

// RemoteSocket is the API socket of the service.
type RemoteSocket struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
}

// Pasta describes the rootless network helper.
type Pasta struct {
	Executable string `json:"executable"`
	Package    string `json:"package"`
	Version    string `json:"version"`
}
