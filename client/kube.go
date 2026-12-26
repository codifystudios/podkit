package client

import (
	"context"
	"io"

	"github.com/codifystudios/podkit/api/types/kube"
	kubeapi "github.com/codifystudios/podkit/internal/api/kube"
)

func (c *Client) kubeAPI() *kubeapi.Client {
	return kubeapi.New(c.resourceBackend())
}

// KubePlay creates the workloads of a YAML document. Containers that fail are
// returned as an error together with the report.
func (c *Client) KubePlay(ctx context.Context, yaml io.Reader, opts kube.PlayOptions) (kube.Report, error) {
	return c.kubeAPI().Play(ctx, yaml, opts)
}

// KubePlayArchive plays a TAR archive that holds play.yaml at its root together
// with the build contexts it refers to.
func (c *Client) KubePlayArchive(ctx context.Context, archive io.Reader, opts kube.PlayOptions) (kube.Report, error) {
	return c.kubeAPI().PlayArchive(ctx, archive, opts)
}

// KubeDown removes the workloads of a YAML document, including its secrets.
// Networks are kept.
func (c *Client) KubeDown(ctx context.Context, yaml io.Reader, opts kube.DownOptions) (kube.Report, error) {
	return c.kubeAPI().Down(ctx, yaml, opts)
}

// KubeApply deploys a YAML document to a Kubernetes cluster.
func (c *Client) KubeApply(ctx context.Context, yaml io.Reader, opts kube.ApplyOptions) error {
	return c.kubeAPI().Apply(ctx, yaml, opts)
}
