package system

// Info describes the Podman host and its storage.
type Info struct {
	Host    Host    `json:"host"`
	Store   Store   `json:"store"`
	Version Version `json:"version"`
	Plugins Plugins `json:"plugins"`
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
}

// Distribution identifies the host operating system.
type Distribution struct {
	Distribution string `json:"distribution"`
	Version      string `json:"version"`
	Codename     string `json:"codename,omitempty"`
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
}

// Security lists the security features of the host.
type Security struct {
	Rootless bool `json:"rootless"`
	Seccomp  bool `json:"seccompEnabled"`
	AppArmor bool `json:"apparmorEnabled"`
	SELinux  bool `json:"selinuxEnabled"`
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
}

// Version is the version reported as part of Info.
type Version struct {
	APIVersion string
	Version    string
	GoVersion  string
	GitCommit  string
	BuiltTime  string
	Built      int64
	OsArch     string
	Os         string
}
