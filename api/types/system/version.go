package system

// VersionReport describes the Podman service and its components.
type VersionReport struct {
	Platform      Platform
	Version       string
	APIVersion    string `json:"ApiVersion"`
	MinAPIVersion string
	GitCommit     string
	GoVersion     string
	Os            string
	Arch          string
	KernelVersion string
	BuildTime     string
	Experimental  bool
	Components    []ComponentVersion
}

// Platform names the platform of the service.
type Platform struct {
	Name string
}

// ComponentVersion is the version of one component.
type ComponentVersion struct {
	Name    string
	Version string
	Details map[string]string
}
