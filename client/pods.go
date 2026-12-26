package client

import (
	"context"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/pod"
	podsapi "github.com/codifystudios/podkit/internal/api/pods"
	"github.com/codifystudios/podkit/pkg/stream"
)

func (c *Client) podsAPI() *podsapi.Client {
	return podsapi.New(c.resourceBackend())
}

// PodStart starts all containers of a pod. A running pod is reported as an API
// error with status 304.
func (c *Client) PodStart(ctx context.Context, name string) error {
	return c.podsAPI().Start(ctx, name)
}

// PodStop stops a running pod. A pod that is not fully running, including a
// degraded one, is left alone and reported with status 304.
func (c *Client) PodStop(ctx context.Context, name string, opts pod.StopOptions) error {
	return c.podsAPI().Stop(ctx, name, opts)
}

// PodRestart restarts all containers of a pod.
func (c *Client) PodRestart(ctx context.Context, name string) error {
	return c.podsAPI().Restart(ctx, name)
}

// PodPause suspends all containers of a pod.
func (c *Client) PodPause(ctx context.Context, name string) error {
	return c.podsAPI().Pause(ctx, name)
}

// PodUnpause resumes a paused pod.
func (c *Client) PodUnpause(ctx context.Context, name string) error {
	return c.podsAPI().Unpause(ctx, name)
}

// PodKill sends a signal to all containers.
func (c *Client) PodKill(ctx context.Context, name string, opts pod.KillOptions) error {
	return c.podsAPI().Kill(ctx, name, opts)
}

// PodRemove deletes a pod together with its containers.
func (c *Client) PodRemove(ctx context.Context, name string, opts pod.RemoveOptions) (pod.RemoveReport, error) {
	return c.podsAPI().Remove(ctx, name, opts)
}

// PodPrune removes all pods that have run and are stopped now. The API does not
// support filters here.
// It requires opts.Confirm.
func (c *Client) PodPrune(ctx context.Context, opts pod.PruneOptions) ([]pod.PruneReport, error) {
	return c.podsAPI().Prune(ctx, opts)
}

// PodList returns the pods matching the filters.
func (c *Client) PodList(ctx context.Context, opts pod.ListOptions) ([]pod.Summary, error) {
	return c.podsAPI().List(ctx, opts)
}

// PodInspect returns the state of a pod.
func (c *Client) PodInspect(ctx context.Context, name string) (pod.Inspect, error) {
	return c.podsAPI().Inspect(ctx, name)
}

// PodExists reports whether a pod exists.
func (c *Client) PodExists(ctx context.Context, name string) (bool, error) {
	return c.podsAPI().Exists(ctx, name)
}

// PodCreate creates a pod and returns its ID.
func (c *Client) PodCreate(ctx context.Context, spec pod.CreateSpec) (string, error) {
	return c.podsAPI().Create(ctx, spec)
}

// PodTop returns the processes running in a pod.
func (c *Client) PodTop(ctx context.Context, name string, opts pod.TopOptions) (container.TopResponse, error) {
	return c.podsAPI().Top(ctx, name, opts)
}

// PodTopStream repeats the process listing until it is closed.
func (c *Client) PodTopStream(ctx context.Context, name string, opts pod.TopOptions) (*stream.Values[container.TopResponse], error) {
	return c.podsAPI().TopStream(ctx, name, opts)
}

// PodStats returns one sample of the containers in the selected pods.
func (c *Client) PodStats(ctx context.Context, opts pod.StatsOptions) ([]pod.Usage, error) {
	return c.podsAPI().Stats(ctx, opts)
}

// PodStatsStream samples until it is closed.
func (c *Client) PodStatsStream(ctx context.Context, opts pod.StatsOptions) (*stream.Values[[]pod.Usage], error) {
	return c.podsAPI().StatsStream(ctx, opts)
}
