package container

import "encoding/json"

// CreateSpec describes the configuration of a new container.
type CreateSpec struct {
	Name       string            `json:"name,omitempty"`
	Image      string            `json:"image,omitempty"`
	Rootfs     string            `json:"rootfs,omitempty"`
	Pod        string            `json:"pod,omitempty"`
	Hostname   string            `json:"hostname,omitempty"`
	User       string            `json:"user,omitempty"`
	WorkDir    string            `json:"work_dir,omitempty"`
	Command    []string          `json:"command,omitempty"`
	Entrypoint []string          `json:"entrypoint,omitempty"`
	Env        map[string]string `json:"env,omitempty"`
	// SecretEnv maps environment variable names to secret names.
	SecretEnv      map[string]string         `json:"secret_env,omitempty"`
	Secrets        []Secret                  `json:"secrets,omitempty"`
	Labels         map[string]string         `json:"labels,omitempty"`
	Annotations    map[string]string         `json:"annotations,omitempty"`
	Terminal       *bool                     `json:"terminal,omitempty"`
	Stdin          *bool                     `json:"stdin,omitempty"`
	Privileged     *bool                     `json:"privileged,omitempty"`
	ReadOnlyFS     *bool                     `json:"read_only_filesystem,omitempty"`
	CapAdd         []string                  `json:"cap_add,omitempty"`
	CapDrop        []string                  `json:"cap_drop,omitempty"`
	RestartPolicy  string                    `json:"restart_policy,omitempty"`
	RestartRetries *uint                     `json:"restart_tries,omitempty"`
	StopTimeout    *uint                     `json:"stop_timeout,omitempty"`
	PortMappings   []PortMapping             `json:"portmappings,omitempty"`
	NetNS          *Namespace                `json:"netns,omitempty"`
	Networks       map[string]NetworkOptions `json:"networks,omitempty"`
	Mounts         []MountSpec               `json:"mounts,omitempty"`
	Volumes        []NamedVolume             `json:"volumes,omitempty"`
	ResourceLimits *ResourceLimits           `json:"resource_limits,omitempty"`
	HealthConfig   *HealthCheckSpec          `json:"healthconfig,omitempty"`

	// Process.
	Init       *bool  `json:"init,omitempty"`
	InitPath   string `json:"init_path,omitempty"`
	StopSignal *int   `json:"stop_signal,omitempty"`
	// Timeout stops the container after this many seconds.
	Timeout     uint              `json:"timeout,omitempty"`
	EnvHost     *bool             `json:"env_host,omitempty"`
	HTTPProxy   *bool             `json:"httpproxy,omitempty"`
	EnvMerge    []string          `json:"envmerge,omitempty"`
	UnsetEnv    []string          `json:"unsetenv,omitempty"`
	UnsetEnvAll *bool             `json:"unsetenvall,omitempty"`
	Sysctl      map[string]string `json:"sysctl,omitempty"`
	Timezone    string            `json:"timezone,omitempty"`
	Personality *Personality      `json:"personality,omitempty"`
	Umask       string            `json:"umask,omitempty"`

	// Lifecycle.
	// Remove deletes the container when it exits.
	Remove      *bool `json:"remove,omitempty"`
	RemoveImage *bool `json:"removeImage,omitempty"`
	// Systemd is "true", "false" or "always".
	Systemd              string   `json:"systemd,omitempty"`
	SdNotifyMode         string   `json:"sdnotifyMode,omitempty"`
	OCIRuntime           string   `json:"oci_runtime,omitempty"`
	ConmonPidFile        string   `json:"conmon_pid_file,omitempty"`
	DependencyContainers []string `json:"dependencyContainers,omitempty"`
	InitContainerType    string   `json:"init_container_type,omitempty"`
	CreateCommand        []string `json:"containerCreateCommand,omitempty"`

	// Image and storage.
	RawImageName      string            `json:"raw_image_name,omitempty"`
	ImageOS           string            `json:"image_os,omitempty"`
	ImageArch         string            `json:"image_arch,omitempty"`
	ImageVariant      string            `json:"image_variant,omitempty"`
	ImageVolumeMode   string            `json:"image_volume_mode,omitempty"`
	RootfsOverlay     *bool             `json:"rootfs_overlay,omitempty"`
	RootfsMapping     *string           `json:"rootfs_mapping,omitempty"`
	RootfsPropagation string            `json:"rootfs_propagation,omitempty"`
	VolumesFrom       []string          `json:"volumes_from,omitempty"`
	OverlayVolumes    []OverlayVolume   `json:"overlay_volumes,omitempty"`
	ImageVolumes      []ImageVolume     `json:"image_volumes,omitempty"`
	ArtifactVolumes   []ArtifactVolume  `json:"artifact_volumes,omitempty"`
	StorageOpts       map[string]string `json:"storage_opts,omitempty"`
	ShmSize           *int64            `json:"shm_size,omitempty"`
	ShmSizeSystemd    *int64            `json:"shm_size_systemd,omitempty"`
	CreateWorkingDir  *bool             `json:"create_working_dir,omitempty"`
	Volatile          *bool             `json:"volatile,omitempty"`
	ChrootDirs        []string          `json:"chroot_directories,omitempty"`

	// Devices.
	Devices     []Device     `json:"devices,omitempty"`
	DeviceRules []DeviceRule `json:"device_cgroup_rule,omitempty"`
	DevicesFrom []string     `json:"devices_from,omitempty"`
	HostDevices []Device     `json:"host_device_list,omitempty"`
	GPUs        []string     `json:"gpus,omitempty"`

	// Security.
	Groups             []string `json:"groups,omitempty"`
	HostUsers          []string `json:"hostusers,omitempty"`
	SelinuxOpts        []string `json:"selinux_opts,omitempty"`
	ApparmorProfile    string   `json:"apparmor_profile,omitempty"`
	SeccompPolicy      string   `json:"seccomp_policy,omitempty"`
	SeccompProfilePath string   `json:"seccomp_profile_path,omitempty"`
	// SeccompProfile is the JSON of a profile.
	SeccompProfile  string      `json:"seccomp_profile,omitempty"`
	NoNewPrivileges *bool       `json:"no_new_privileges,omitempty"`
	IDMappings      *IDMappings `json:"idmappings,omitempty"`
	ReadWriteTmpfs  *bool       `json:"read_write_tmpfs,omitempty"`
	LabelNested     *bool       `json:"label_nested,omitempty"`
	ProcOpts        []string    `json:"procfs_opts,omitempty"`
	Mask            []string    `json:"mask,omitempty"`
	Unmask          []string    `json:"unmask,omitempty"`
	ManagePassword  *bool       `json:"manage_password,omitempty"`
	PasswdEntry     string      `json:"passwd_entry,omitempty"`
	GroupEntry      string      `json:"group_entry,omitempty"`

	// Namespaces and cgroups.
	PidNS        *Namespace `json:"pidns,omitempty"`
	IpcNS        *Namespace `json:"ipcns,omitempty"`
	UtsNS        *Namespace `json:"utsns,omitempty"`
	UserNS       *Namespace `json:"userns,omitempty"`
	CgroupNS     *Namespace `json:"cgroupns,omitempty"`
	CgroupsMode  string     `json:"cgroups_mode,omitempty"`
	CgroupParent string     `json:"cgroup_parent,omitempty"`

	// Network.
	// Expose maps container ports to protocols such as "tcp,udp".
	Expose              map[uint16]string   `json:"expose,omitempty"`
	PublishExposedPorts *bool               `json:"publish_image_ports,omitempty"`
	NetworkOrder        []string            `json:"networkOrder,omitempty"`
	NetworkOptions      map[string][]string `json:"network_options,omitempty"`
	DNSServers          []string            `json:"dns_server,omitempty"`
	DNSSearch           []string            `json:"dns_search,omitempty"`
	DNSOptions          []string            `json:"dns_option,omitempty"`
	// HostAdd holds entries such as "name:address".
	HostAdd            []string `json:"hostadd,omitempty"`
	BaseHostsFile      string   `json:"base_hosts_file,omitempty"`
	UseImageResolvConf *bool    `json:"use_image_resolve_conf,omitempty"`
	UseImageHostname   *bool    `json:"use_image_hostname,omitempty"`
	UseImageHosts      *bool    `json:"use_image_hosts,omitempty"`

	// Resources.
	Rlimits     []Rlimit  `json:"r_limits,omitempty"`
	OOMScoreAdj *int      `json:"oom_score_adj,omitempty"`
	IntelRdt    *IntelRdt `json:"intelRdt,omitempty"`
	// Unified sets cgroup v2 files.
	Unified           map[string]string         `json:"unified,omitempty"`
	WeightDevice      map[string]DeviceWeight   `json:"weightDevice,omitempty"`
	ThrottleReadBps   map[string]DeviceThrottle `json:"throttleReadBpsDevice,omitempty"`
	ThrottleWriteBps  map[string]DeviceThrottle `json:"throttleWriteBpsDevice,omitempty"`
	ThrottleReadIOPS  map[string]DeviceThrottle `json:"throttleReadIOPSDevice,omitempty"`
	ThrottleWriteIOPS map[string]DeviceThrottle `json:"throttleWriteIOPSDevice,omitempty"`

	// Logging and health.
	Log                  *LogSpec            `json:"log_configuration,omitempty"`
	HealthOnFailure      HealthAction        `json:"health_check_on_failure_action,omitempty"`
	StartupHealthConfig  *StartupHealthCheck `json:"startupHealthConfig,omitempty"`
	HealthLogDestination string              `json:"healthLogDestination,omitempty"`
	HealthMaxLogCount    *uint               `json:"healthMaxLogCount,omitempty"`
	HealthMaxLogSize     *uint               `json:"healthMaxLogSize,omitempty"`
}

// CreateResponse contains the result of a container creation request.
type CreateResponse struct {
	ID       string   `json:"Id"`
	Warnings []string `json:"Warnings"`
}

// Namespace describes a container namespace configuration.
type Namespace struct {
	Mode  string `json:"nsmode,omitempty"`
	Value string `json:"value,omitempty"`
}

// NetworkOptions configures a container's connection to a network.
type NetworkOptions struct {
	Aliases       []string `json:"aliases,omitempty"`
	StaticIPs     []string `json:"static_ips,omitempty"`
	StaticMAC     string   `json:"static_mac,omitempty"`
	InterfaceName string   `json:"interface_name,omitempty"`

	Options map[string]string `json:"options,omitempty"`
}

// MountSpec describes a filesystem mount for a new container.
type MountSpec struct {
	Type        string   `json:"type,omitempty"`
	Source      string   `json:"source,omitempty"`
	Destination string   `json:"destination"`
	Options     []string `json:"options,omitempty"`
}

// NamedVolume describes a named volume attached to a container.
type NamedVolume struct {
	Name    string   `json:"name,omitempty"`
	Dest    string   `json:"dest"`
	Options []string `json:"options,omitempty"`
	SubPath string   `json:"subPath,omitempty"`
}

// Secret mounts a secret as a file below /run/secrets.
type Secret struct {
	Source string
	Target string
	UID    uint32
	GID    uint32
	// Mode of the file. Zero means 0444.
	Mode uint32
}

// MarshalJSON applies the default file mode. A zero mode would leave the file
// without any permissions.
func (s Secret) MarshalJSON() ([]byte, error) {
	type plain Secret
	if s.Mode == 0 {
		s.Mode = 0o444
	}
	return json.Marshal(plain(s))
}

// HealthCheckSpec configures a container health check.
// Duration fields are expressed in nanoseconds.
type HealthCheckSpec struct {
	Test        []string `json:"Test,omitempty"`
	Interval    int64    `json:"Interval,omitempty"`
	Timeout     int64    `json:"Timeout,omitempty"`
	StartPeriod int64    `json:"StartPeriod,omitempty"`
	Retries     int      `json:"Retries,omitempty"`
	// StartInterval applies during the start period.
	StartInterval int64 `json:"StartInterval,omitempty"`
}
