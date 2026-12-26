package types

import "strings"

// Service is one service of a project. Keys that are not listed here are
// rejected by the loader.
type Service struct {
	Image         string   `yaml:"image,omitempty"`
	Build         *Build   `yaml:"build,omitempty"`
	PullPolicy    string   `yaml:"pull_policy,omitempty"`
	Platform      string   `yaml:"platform,omitempty"`
	ContainerName string   `yaml:"container_name,omitempty"`
	Profiles      []string `yaml:"profiles,omitempty"`
	Scale         *Int     `yaml:"scale,omitempty"`
	Deploy        *Deploy  `yaml:"deploy,omitempty"`

	Command         Words                `yaml:"command,omitempty"`
	Entrypoint      Words                `yaml:"entrypoint,omitempty"`
	Environment     map[string]*string   `yaml:"environment,omitempty"`
	EnvFile         []EnvFile            `yaml:"env_file,omitempty"`
	WorkingDir      string               `yaml:"working_dir,omitempty"`
	User            string               `yaml:"user,omitempty"`
	GroupAdd        []string             `yaml:"group_add,omitempty"`
	Hostname        string               `yaml:"hostname,omitempty"`
	TTY             Bool                 `yaml:"tty,omitempty"`
	StdinOpen       Bool                 `yaml:"stdin_open,omitempty"`
	Init            *Bool                `yaml:"init,omitempty"`
	Restart         string               `yaml:"restart,omitempty"`
	StopSignal      string               `yaml:"stop_signal,omitempty"`
	StopGracePeriod *Duration            `yaml:"stop_grace_period,omitempty"`
	Healthcheck     *Healthcheck         `yaml:"healthcheck,omitempty"`
	DependsOn       map[string]DependsOn `yaml:"depends_on,omitempty"`
	Logging         *Logging             `yaml:"logging,omitempty"`
	Labels          map[string]string    `yaml:"labels,omitempty"`
	Annotations     map[string]string    `yaml:"annotations,omitempty"`

	Ports       []Port                     `yaml:"ports,omitempty"`
	Expose      []string                   `yaml:"expose,omitempty"`
	Networks    map[string]*ServiceNetwork `yaml:"networks,omitempty"`
	NetworkMode string                     `yaml:"network_mode,omitempty"`
	DNS         []string                   `yaml:"dns,omitempty"`
	DNSSearch   []string                   `yaml:"dns_search,omitempty"`
	DNSOptions  []string                   `yaml:"dns_opt,omitempty"`
	ExtraHosts  []string                   `yaml:"extra_hosts,omitempty"`

	Volumes []Mount     `yaml:"volumes,omitempty"`
	Tmpfs   []string    `yaml:"tmpfs,omitempty"`
	Secrets []SecretRef `yaml:"secrets,omitempty"`
	Configs []SecretRef `yaml:"configs,omitempty"`
	ShmSize ByteSize    `yaml:"shm_size,omitempty"`

	Privileged  Bool              `yaml:"privileged,omitempty"`
	ReadOnly    Bool              `yaml:"read_only,omitempty"`
	CapAdd      []string          `yaml:"cap_add,omitempty"`
	CapDrop     []string          `yaml:"cap_drop,omitempty"`
	SecurityOpt []string          `yaml:"security_opt,omitempty"`
	Devices     []string          `yaml:"devices,omitempty"`
	Sysctls     map[string]string `yaml:"sysctls,omitempty"`
	Ulimits     map[string]Ulimit `yaml:"ulimits,omitempty"`
	PID         string            `yaml:"pid,omitempty"`
	IPC         string            `yaml:"ipc,omitempty"`
	UTS         string            `yaml:"uts,omitempty"`
	UsernsMode  string            `yaml:"userns_mode,omitempty"`
	Cgroup      string            `yaml:"cgroup,omitempty"`

	CgroupParent   string   `yaml:"cgroup_parent,omitempty"`
	CPUs           Float    `yaml:"cpus,omitempty"`
	CPUShares      Int      `yaml:"cpu_shares,omitempty"`
	CPUQuota       Int      `yaml:"cpu_quota,omitempty"`
	CPUPeriod      Int      `yaml:"cpu_period,omitempty"`
	CPUSet         string   `yaml:"cpuset,omitempty"`
	MemLimit       ByteSize `yaml:"mem_limit,omitempty"`
	MemReservation ByteSize `yaml:"mem_reservation,omitempty"`
	MemSwapLimit   ByteSize `yaml:"memswap_limit,omitempty"`
	PidsLimit      Int      `yaml:"pids_limit,omitempty"`
	OOMScoreAdj    *Int     `yaml:"oom_score_adj,omitempty"`
	OOMKillDisable Bool     `yaml:"oom_kill_disable,omitempty"`

	VolumesFrom       []string `yaml:"volumes_from,omitempty"`
	DeviceCgroupRules []string `yaml:"device_cgroup_rules,omitempty"`
	Runtime           string   `yaml:"runtime,omitempty"`
	GPUs              []GPU    `yaml:"gpus,omitempty"`
	MACAddress        string   `yaml:"mac_address,omitempty"`
}

// GPU asks for graphics devices. Count is "all" or empty if IDs are given.
type GPU struct {
	Driver       string   `yaml:"driver,omitempty"`
	Count        string   `yaml:"count,omitempty"`
	DeviceIDs    []string `yaml:"device_ids,omitempty"`
	Capabilities []string `yaml:"capabilities,omitempty"`
}

// NamespaceServices lists the services whose namespaces s joins.
func (s Service) NamespaceServices() []string {
	var out []string
	for _, mode := range []string{s.NetworkMode, s.PID, s.IPC} {
		if name, ok := strings.CutPrefix(mode, "service:"); ok {
			out = append(out, name)
		}
	}
	return out
}

// Replicas is the number of containers the service should have.
func (s Service) Replicas() int {
	switch {
	case s.Scale != nil:
		return int(*s.Scale)
	case s.Deploy != nil && s.Deploy.Replicas != nil:
		return int(*s.Deploy.Replicas)
	}
	return 1
}

// Build configures building the image of a service.
type Build struct {
	Context            string            `yaml:"context,omitempty"`
	Dockerfile         string            `yaml:"dockerfile,omitempty"`
	DockerfileInline   string            `yaml:"dockerfile_inline,omitempty"`
	Args               map[string]string `yaml:"args,omitempty"`
	Target             string            `yaml:"target,omitempty"`
	Labels             map[string]string `yaml:"labels,omitempty"`
	Tags               []string          `yaml:"tags,omitempty"`
	NoCache            Bool              `yaml:"no_cache,omitempty"`
	Pull               Bool              `yaml:"pull,omitempty"`
	Platforms          []string          `yaml:"platforms,omitempty"`
	AdditionalContexts map[string]string `yaml:"additional_contexts,omitempty"`
	ShmSize            ByteSize          `yaml:"shm_size,omitempty"`
	Network            string            `yaml:"network,omitempty"`
	CacheFrom          []string          `yaml:"cache_from,omitempty"`
	CacheTo            []string          `yaml:"cache_to,omitempty"`
	ExtraHosts         []string          `yaml:"extra_hosts,omitempty"`
	Secrets            []SecretRef       `yaml:"secrets,omitempty"`
}

// Deploy holds the parts of the deploy section that apply to one host.
type Deploy struct {
	Replicas  *Int      `yaml:"replicas,omitempty"`
	Resources Resources `yaml:"resources,omitempty"`
}

// Resources are the limits and reservations of a service.
type Resources struct {
	Limits       Limits      `yaml:"limits,omitempty"`
	Reservations Reservation `yaml:"reservations,omitempty"`
}

// Limits caps what a container may use.
type Limits struct {
	CPUs   Float    `yaml:"cpus,omitempty"`
	Memory ByteSize `yaml:"memory,omitempty"`
	Pids   Int      `yaml:"pids,omitempty"`
}

// Reservation is what a container is guaranteed.
type Reservation struct {
	Memory ByteSize `yaml:"memory,omitempty"`
}

// EnvFile is a file of variables.
type EnvFile struct {
	Path     string `yaml:"path"`
	Required Bool   `yaml:"required"`
}

// Healthcheck tells whether a container works.
type Healthcheck struct {
	Test          []string  `yaml:"test,omitempty"`
	Interval      *Duration `yaml:"interval,omitempty"`
	Timeout       *Duration `yaml:"timeout,omitempty"`
	StartPeriod   *Duration `yaml:"start_period,omitempty"`
	StartInterval *Duration `yaml:"start_interval,omitempty"`
	Retries       *Int      `yaml:"retries,omitempty"`
	Disable       Bool      `yaml:"disable,omitempty"`
}

// The conditions of a dependency.
const (
	ServiceStarted   = "service_started"
	ServiceHealthy   = "service_healthy"
	ServiceCompleted = "service_completed_successfully"
)

// DependsOn is a dependency on another service.
type DependsOn struct {
	Condition string `yaml:"condition"`
	Restart   Bool   `yaml:"restart,omitempty"`
	Required  Bool   `yaml:"required"`
}

// Logging selects the log driver.
type Logging struct {
	Driver  string            `yaml:"driver,omitempty"`
	Options map[string]string `yaml:"options,omitempty"`
}

// Port publishes a container port.
type Port struct {
	Target    Int    `yaml:"target"`
	Published string `yaml:"published,omitempty"`
	HostIP    string `yaml:"host_ip,omitempty"`
	Protocol  string `yaml:"protocol,omitempty"`
}

// ServiceNetwork is the membership of a service in a network.
type ServiceNetwork struct {
	Aliases     []string `yaml:"aliases,omitempty"`
	IPv4Address string   `yaml:"ipv4_address,omitempty"`
	IPv6Address string   `yaml:"ipv6_address,omitempty"`
	MACAddress  string   `yaml:"mac_address,omitempty"`
}

// The types of a mount.
const (
	MountBind   = "bind"
	MountVolume = "volume"
	MountTmpfs  = "tmpfs"
)

// Mount attaches a directory or volume.
type Mount struct {
	Type     string        `yaml:"type"`
	Source   string        `yaml:"source,omitempty"`
	Target   string        `yaml:"target"`
	ReadOnly Bool          `yaml:"read_only,omitempty"`
	Bind     BindOptions   `yaml:"bind,omitempty"`
	Volume   VolumeOptions `yaml:"volume,omitempty"`
	Tmpfs    TmpfsOptions  `yaml:"tmpfs,omitempty"`
}

// BindOptions apply to bind mounts.
type BindOptions struct {
	CreateHostPath Bool   `yaml:"create_host_path,omitempty"`
	Propagation    string `yaml:"propagation,omitempty"`
	// SELinux is "z" or "Z".
	SELinux string `yaml:"selinux,omitempty"`
}

// VolumeOptions apply to volume mounts.
type VolumeOptions struct {
	NoCopy  Bool   `yaml:"nocopy,omitempty"`
	Subpath string `yaml:"subpath,omitempty"`
}

// TmpfsOptions apply to tmpfs mounts.
type TmpfsOptions struct {
	Size ByteSize `yaml:"size,omitempty"`
	Mode Mode     `yaml:"mode,omitempty"`
}

// SecretRef mounts a secret or config into a service.
type SecretRef struct {
	Source string `yaml:"source"`
	Target string `yaml:"target,omitempty"`
	UID    Int    `yaml:"uid,omitempty"`
	GID    Int    `yaml:"gid,omitempty"`
	Mode   Mode   `yaml:"mode,omitempty"`
}

// Ulimit limits a process resource.
type Ulimit struct {
	Soft Int `yaml:"soft"`
	Hard Int `yaml:"hard"`
}
