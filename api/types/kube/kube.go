// Package kube contains the types for Kubernetes YAML and systemd units.
package kube

import "github.com/codifystudios/podkit/api/types/registry"

// PlayOptions configures creating workloads from Kubernetes YAML.
type PlayOptions struct {
	Annotations map[string]string
	Labels      map[string]string
	// Networks to join. Without one Podman creates and keeps the network
	// podman-default-kube-network.
	Networks     []string
	PublishPorts []string
	StaticIPs    []string
	StaticMACs   []string
	LogDriver    string
	LogOptions   []string
	Userns       string
	// Validate is "ignore", "warn" or "strict".
	Validate         string
	NoHostname       bool
	NoHosts          bool
	NoTrunc          bool
	Replace          bool
	PublishAllPorts  bool
	ServiceContainer bool
	// Wait blocks until the workloads exit and then removes them.
	Wait         bool
	NoPodPrefix  bool
	MultiplePods bool
	// Start defaults to true.
	Start     *bool
	Build     *bool
	TLSVerify *bool
	Auth      *registry.AuthConfig
}

// Report describes what playing or removing YAML did.
type Report struct {
	Pods               []Pod
	Volumes            []Volume
	Secrets            []Secret
	ServiceContainerID string
	ValidationWarnings []string
	ExitCode           *int32

	// The following fields are set by Down.
	StoppedPods    []string `json:"-"`
	RemovedPods    []string `json:"-"`
	RemovedVolumes []string `json:"-"`
	RemovedSecrets []string `json:"-"`
}

// Pod is a created pod.
type Pod struct {
	ID              string
	Containers      []string
	InitContainers  []string
	Logs            []string
	ContainerErrors []string
}

// Volume is a created volume.
type Volume struct {
	Name string
}

// Secret is a created secret.
type Secret struct {
	CreateReport *struct{ ID string }
}

// DownOptions configures removing the workloads of YAML.
type DownOptions struct {
	// Force also removes their volumes, which deletes data.
	Force bool
}

// ApplyOptions configures deploying YAML to a Kubernetes cluster. Paths are
// on the Podman host.
type ApplyOptions struct {
	Kubeconfig string
	CACertFile string
	Namespace  string
}

// GenerateOptions configures creating Kubernetes YAML.
type GenerateOptions struct {
	// Type is "pod", "deployment", "daemonset" or "job".
	Type     string
	Replicas int32
	// Service also creates a service definition.
	Service    bool
	PodmanOnly bool
	NoTrunc    bool
}

// SystemdOptions configures creating systemd units. Nil uses the server
// default; an empty string is a valid prefix or separator.
type SystemdOptions struct {
	UseName bool
	// New units create their containers on start. It only works for
	// containers created with the podman CLI.
	New              bool
	NoHeader         bool
	TemplateUnitFile bool
	RestartPolicy    *string
	RestartSec       uint
	StopTimeout      *uint
	StartTimeout     *uint
	ContainerPrefix  *string
	PodPrefix        *string
	Separator        *string
	Wants            []string
	After            []string
	Requires         []string
	Env              []string
}
