package image

import (
	"io"
	"time"
)

// BuildContext is an additional build context. Exactly one field is set.
type BuildContext struct {
	// Image is an image reference.
	Image string
	// URL is downloaded by the server.
	URL string
	// Path is a directory on the Podman host, for BuildLocal.
	Path string
	// Archive is a TAR stream that Build uploads. It needs Podman 5.6.
	Archive io.Reader
}

// IDMap maps a range of user or group IDs.
type IDMap struct {
	ContainerID uint32 `json:"containerID"`
	HostID      uint32 `json:"hostID"`
	Size        uint32 `json:"size"`
}

// IDMappings configures the user namespace of build containers.
type IDMappings struct {
	HostUIDMapping bool
	HostGIDMapping bool
	UIDMap         []IDMap
	GIDMap         []IDMap
	AutoUserNs     bool
}

// NamespaceOption configures one namespace of build containers.
type NamespaceOption struct {
	// Name is such as "network" or "pid".
	Name string
	Host bool
	Path string
}

// SBOM configures scanning for a software bill of materials.
type SBOM struct {
	ScannerImage string
	Commands     []string
	// MergeStrategy is such as "cat" or "merge-cyclonedx-by-component-name-and-version".
	MergeStrategy   string
	Output          string
	PURLOutput      string
	ImageOutput     string
	ImagePURLOutput string
}

// BuildSettings are the less common build options. Zero values are not sent.
type BuildSettings struct {
	// Platforms builds for several platforms, usually with Manifest.
	Platforms    []string
	AllPlatforms *bool
	Manifest     string
	From         string
	IgnoreFile   string
	Excludes     []string

	Annotations      []string
	UnsetAnnotations []string
	LayerLabels      []string
	UnsetLabels      []string
	LabelOpts        []string
	Env              []string
	UnsetEnv         []string
	CPPFlags         []string

	ExtraHosts []string
	NoHosts    *bool
	DNSServers []string
	DNSSearch  []string
	DNSOptions []string
	// NetworkMode is "NetworkDefault", "NetworkDisabled" or "NetworkEnabled".
	NetworkMode string
	HTTPProxy   *bool

	AddCapabilities  []string
	DropCapabilities []string
	Devices          []string
	GroupAdd         []string
	SeccompProfile   string
	AppArmorProfile  string
	Isolation        string
	IDMappings       *IDMappings
	Namespaces       []NamespaceOption
	IdentityLabel    *bool

	// Volumes are mounted during the build, as "host:container:options".
	Volumes            []string
	TransientRunMounts []string
	// Secrets are specifications such as "id=token,src=token.txt". src is
	// read relative to the build context.
	Secrets []string

	CPUPeriod    uint64
	CPUQuota     int64
	CPUShares    uint64
	CPUSetCPUs   string
	CPUSetMems   string
	Memory       int64
	MemorySwap   int64
	ShmSize      int64
	Ulimits      []string
	CgroupParent string
	Jobs         *int

	CacheFrom []string
	CacheTo   []string
	CacheTTL  time.Duration

	CompressionFormat      CompressionFormat
	CompressionLevel       *int
	ForceCompressionFormat *bool
	Squash                 *bool
	OmitHistory            *bool

	SkipUnusedStages   *bool
	SaveStages         *bool
	StageLabels        *bool
	InheritLabels      *bool
	InheritAnnotations *bool
	CreatedAnnotation  *bool
	CompatVolumes      *bool
	// IgnoreUnknownInstructions skips unknown Containerfile instructions.
	IgnoreUnknownInstructions *bool

	OSVersion        string
	OSFeatures       []string
	SourceDateEpoch  *time.Time
	Timestamp        *time.Time
	RewriteTimestamp *bool
	// SourcePolicy is the JSON of a BuildKit source policy.
	SourcePolicy string

	// Registry is the default registry for short names.
	Registry      string
	Retry         *int
	RetryDelay    time.Duration
	LogRusage     *bool
	RusageLogFile string
	SBOM          *SBOM
}
