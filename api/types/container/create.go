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
}
