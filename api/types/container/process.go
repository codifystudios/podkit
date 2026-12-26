package container

// Device gives a container access to a host device. Path may be written as
// "host:container:rwm".
type Device struct {
	Path     string  `json:"path"`
	Type     string  `json:"type,omitempty"`
	Major    int64   `json:"major,omitempty"`
	Minor    int64   `json:"minor,omitempty"`
	FileMode *uint32 `json:"fileMode,omitempty"`
	UID      *uint32 `json:"uid,omitempty"`
	GID      *uint32 `json:"gid,omitempty"`
}

// Rlimit limits a process resource. Type is such as "nofile".
type Rlimit struct {
	Type string `json:"type"`
	Soft uint64 `json:"soft"`
	Hard uint64 `json:"hard"`
}

// LogSpec selects where container output is logged.
type LogSpec struct {
	Driver  string            `json:"driver,omitempty"`
	Path    string            `json:"path,omitempty"`
	Size    int64             `json:"size,omitempty"`
	Options map[string]string `json:"options,omitempty"`
}

// Personality sets the execution domain.
type Personality struct {
	// Domain is "LINUX" or "LINUX32".
	Domain string   `json:"domain"`
	Flags  []string `json:"flags,omitempty"`
}

// IntelRdt configures Intel Resource Director Technology.
type IntelRdt struct {
	ClosID           string   `json:"closID,omitempty"`
	L3CacheSchema    string   `json:"l3CacheSchema,omitempty"`
	MemBwSchema      string   `json:"memBwSchema,omitempty"`
	Schemata         []string `json:"schemata,omitempty"`
	EnableMonitoring bool     `json:"enableMonitoring,omitempty"`
}

// HealthAction is what happens when a container becomes unhealthy.
type HealthAction int

// The actions on an unhealthy container.
const (
	HealthActionNone    HealthAction = 0
	HealthActionKill    HealthAction = 2
	HealthActionRestart HealthAction = 3
	HealthActionStop    HealthAction = 4
)

// StartupHealthCheck replaces the health check until it succeeded.
type StartupHealthCheck struct {
	HealthCheckSpec
	Successes int `json:"Successes,omitempty"`
}
