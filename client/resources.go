package client

import (
	"github.com/codifystudios/podkit/client/artifacts"
	"github.com/codifystudios/podkit/client/containers"
	"github.com/codifystudios/podkit/client/exec"
	"github.com/codifystudios/podkit/client/generate"
	"github.com/codifystudios/podkit/client/images"
	"github.com/codifystudios/podkit/client/kube"
	"github.com/codifystudios/podkit/client/manifests"
	"github.com/codifystudios/podkit/client/networks"
	"github.com/codifystudios/podkit/client/pods"
	"github.com/codifystudios/podkit/client/quadlets"
	"github.com/codifystudios/podkit/client/secrets"
	"github.com/codifystudios/podkit/client/system"
	"github.com/codifystudios/podkit/client/volumes"
)

// Containers returns a container API client using the shared
// connection and configuration of the parent client.
func (c *Client) Containers() *containers.Client {
	return containers.New(c.resourceBackend())
}

// Images returns an image API client using the shared
// connection and configuration of the parent client.
func (c *Client) Images() *images.Client {
	return images.New(c.resourceBackend())
}

// Networks returns a network API client using the shared
// connection and configuration of the parent client.
func (c *Client) Networks() *networks.Client {
	return networks.New(c.resourceBackend())
}

// Volumes returns a volume API client using the shared
// connection and configuration of the parent client.
func (c *Client) Volumes() *volumes.Client {
	return volumes.New(c.resourceBackend())
}

// System returns a system API client using the shared
// connection and configuration of the parent client.
func (c *Client) System() *system.Client {
	return system.New(c.resourceBackend())
}

// Exec returns an exec API client using the shared
// connection and configuration of the parent client.
func (c *Client) Exec() *exec.Client {
	return exec.New(c.resourceBackend())
}

// Pods returns a pod API client using the shared
// connection and configuration of the parent client.
func (c *Client) Pods() *pods.Client {
	return pods.New(c.resourceBackend())
}

// Manifests returns a manifest API client using the shared
// connection and configuration of the parent client.
func (c *Client) Manifests() *manifests.Client {
	return manifests.New(c.resourceBackend())
}

// Secrets returns a secret API client using the shared
// connection and configuration of the parent client.
func (c *Client) Secrets() *secrets.Client {
	return secrets.New(c.resourceBackend())
}

// Artifacts returns a artifacts API client using the shared
// connection and configuration of the parent client.
func (c *Client) Artifacts() *artifacts.Client {
	return artifacts.New(c.resourceBackend())
}

// Generate returns a generate API client using the shared
// connection and configuration of the parent client.
func (c *Client) Generate() *generate.Client {
	return generate.New(c.resourceBackend())
}

// Kube returns a kube API client using the shared
// connection and configuration of the parent client.
func (c *Client) Kube() *kube.Client {
	return kube.New(c.resourceBackend())
}

// Quadlets returns a quadlets API client using the shared
// connection and configuration of the parent client.
func (c *Client) Quadlets() *quadlets.Client {
	return quadlets.New(c.resourceBackend())
}
