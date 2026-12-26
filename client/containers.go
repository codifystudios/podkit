package client

import (
	"context"
	"io"

	"github.com/codifystudios/podkit/api/types/container"
	containersapi "github.com/codifystudios/podkit/internal/api/containers"
	"github.com/codifystudios/podkit/pkg/hijack"
	"github.com/codifystudios/podkit/pkg/stream"
)

func (c *Client) containersAPI() *containersapi.Client {
	return containersapi.New(c.resourceBackend())
}

// ContainerStatPath describes a file or directory in a container.
func (c *Client) ContainerStatPath(ctx context.Context, id, path string) (container.PathStat, error) {
	return c.containersAPI().StatPath(ctx, id, path)
}

// ContainerCopyFrom returns a file or directory of a container as a TAR stream.
// The caller must close the returned reader.
func (c *Client) ContainerCopyFrom(ctx context.Context, id, path string) (io.ReadCloser, error) {
	return c.containersAPI().CopyFrom(ctx, id, path)
}

// ContainerCopyTo extracts a TAR stream into a directory of a container.
func (c *Client) ContainerCopyTo(ctx context.Context, id, path string, archive io.Reader, opts container.CopyOptions) error {
	return c.containersAPI().CopyTo(ctx, id, path, archive, opts)
}

// ContainerAttach connects to the streams of a container. Attach before Start to see
// all output. Without any stream selected, output is attached.
func (c *Client) ContainerAttach(ctx context.Context, id string, opts container.AttachOptions) (*hijack.Conn, error) {
	return c.containersAPI().Attach(ctx, id, opts)
}

// ContainerResize changes the terminal size of a running container.
func (c *Client) ContainerResize(ctx context.Context, id string, opts container.ResizeOptions) error {
	return c.containersAPI().Resize(ctx, id, opts)
}

// ContainerDiff returns filesystem changes relative to the
// container's underlying image.
func (c *Client) ContainerDiff(ctx context.Context, id string, opts container.DiffOptions) ([]container.Change, error) {
	return c.containersAPI().Diff(ctx, id, opts)
}

// ContainerExport returns the container filesystem as a TAR stream.
// The caller must close the returned stream.
func (c *Client) ContainerExport(ctx context.Context, id string) (io.ReadCloser, error) {
	return c.containersAPI().Export(ctx, id)
}

// ContainerHealthCheck executes the configured health check of a container.
// A failed health check is returned as a result rather than an API error.
func (c *Client) ContainerHealthCheck(ctx context.Context, id string) (container.HealthCheckResult, error) {
	return c.containersAPI().HealthCheck(ctx, id)
}

// ContainerStart starts an existing container.
func (c *Client) ContainerStart(ctx context.Context, id string) error {
	return c.containersAPI().Start(ctx, id)
}

// ContainerStop stops a running container.
func (c *Client) ContainerStop(ctx context.Context, id string, opts container.StopOptions) error {
	return c.containersAPI().Stop(ctx, id, opts)
}

// ContainerRestart restarts an existing container.
func (c *Client) ContainerRestart(ctx context.Context, id string, opts container.RestartOptions) error {
	return c.containersAPI().Restart(ctx, id, opts)
}

// ContainerKill sends a signal to a container.
func (c *Client) ContainerKill(ctx context.Context, id string, opts container.KillOptions) error {
	return c.containersAPI().Kill(ctx, id, opts)
}

// ContainerPause suspends the processes of a running container.
func (c *Client) ContainerPause(ctx context.Context, id string) error {
	return c.containersAPI().Pause(ctx, id)
}

// ContainerUnpause resumes the processes of a paused container.
func (c *Client) ContainerUnpause(ctx context.Context, id string) error {
	return c.containersAPI().Unpause(ctx, id)
}

// ContainerWait blocks until a requested container condition is met.
// It returns the exit code or a server-defined status value.
func (c *Client) ContainerWait(ctx context.Context, id string, opts container.WaitOptions) (int32, error) {
	return c.containersAPI().Wait(ctx, id, opts)
}

// ContainerLogs returns the raw container log stream.
// The caller must close the returned stream.
func (c *Client) ContainerLogs(ctx context.Context, id string, opts container.LogsOptions) (io.ReadCloser, error) {
	return c.containersAPI().Logs(ctx, id, opts)
}

// ContainerInit prepares a created container without starting its process. A container
// in the wrong state is reported as an API error with status 304.
func (c *Client) ContainerInit(ctx context.Context, id string) error {
	return c.containersAPI().Init(ctx, id)
}

// ContainerCommit creates an image from a container and returns the image ID.
func (c *Client) ContainerCommit(ctx context.Context, id string, opts container.CommitOptions) (string, error) {
	return c.containersAPI().Commit(ctx, id, opts)
}

// ContainerMount mounts the root filesystem of a container on the Podman host and
// returns the path. Rootless services can only do this for some drivers.
func (c *Client) ContainerMount(ctx context.Context, id string) (string, error) {
	return c.containersAPI().Mount(ctx, id)
}

// ContainerUnmount unmounts the root filesystem of a container.
func (c *Client) ContainerUnmount(ctx context.Context, id string) error {
	return c.containersAPI().Unmount(ctx, id)
}

// ContainerMounted returns the mount paths of mounted containers by ID.
func (c *Client) ContainerMounted(ctx context.Context) (map[string]string, error) {
	return c.containersAPI().Mounted(ctx)
}

// ContainerPrune removes stopped containers. It requires opts.Confirm.
// Individual failures are returned together with the reports.
func (c *Client) ContainerPrune(ctx context.Context, opts container.PruneOptions) ([]container.PruneReport, error) {
	return c.containersAPI().Prune(ctx, opts)
}

// ContainerCheckpoint saves the process state of a running container on the host.
func (c *Client) ContainerCheckpoint(ctx context.Context, id string, opts container.CheckpointOptions) (container.CheckpointReport, error) {
	return c.containersAPI().Checkpoint(ctx, id, opts)
}

// ContainerCheckpointExport checkpoints a container and returns the result as an
// archive. The caller must close the returned reader.
func (c *Client) ContainerCheckpointExport(ctx context.Context, id string, opts container.CheckpointOptions) (io.ReadCloser, error) {
	return c.containersAPI().CheckpointExport(ctx, id, opts)
}

// ContainerRestore resumes a checkpointed container, or creates one from a checkpoint
// image when id names an image.
func (c *Client) ContainerRestore(ctx context.Context, id string, opts container.RestoreOptions) (container.CheckpointReport, error) {
	return c.containersAPI().Restore(ctx, id, opts)
}

// ContainerRestoreImport restores a container from a checkpoint archive.
func (c *Client) ContainerRestoreImport(ctx context.Context, archive io.Reader, opts container.RestoreOptions) (container.CheckpointReport, error) {
	return c.containersAPI().RestoreImport(ctx, archive, opts)
}

// ContainerUsage reads the resource usage of one container. Without Stream a single
// sample is returned.
func (c *Client) ContainerUsage(ctx context.Context, id string, opts container.UsageOptions) (*stream.Usage, error) {
	return c.containersAPI().Usage(ctx, id, opts)
}

// ContainerCreate creates a container without starting it.
func (c *Client) ContainerCreate(ctx context.Context, spec container.CreateSpec) (container.CreateResponse, error) {
	return c.containersAPI().Create(ctx, spec)
}

// ContainerRemove removes a container and returns the removal reports.
func (c *Client) ContainerRemove(ctx context.Context, id string, opts container.RemoveOptions) ([]container.RemoveReport, error) {
	return c.containersAPI().Remove(ctx, id, opts)
}

// ContainerRename changes the name of an existing container.
func (c *Client) ContainerRename(ctx context.Context, id string, name string) error {
	return c.containersAPI().Rename(ctx, id, name)
}

// ContainerUpdate updates the resource constraints and restart
// policy of an existing container.
func (c *Client) ContainerUpdate(ctx context.Context, id string, opts container.UpdateOptions) error {
	return c.containersAPI().Update(ctx, id, opts)
}

// ContainerList returns containers matching the specified options.
func (c *Client) ContainerList(ctx context.Context, opts container.ListOptions) ([]container.Summary, error) {
	return c.containersAPI().List(ctx, opts)
}

// ContainerInspect returns detailed information about a container.
func (c *Client) ContainerInspect(ctx context.Context, id string, opts container.InspectOptions) (container.Inspect, error) {
	return c.containersAPI().Inspect(ctx, id, opts)
}

// ContainerExists reports whether a container exists by name or ID.
func (c *Client) ContainerExists(ctx context.Context, id string, opts container.ExistsOptions) (bool, error) {
	return c.containersAPI().Exists(ctx, id, opts)
}

// ContainerStats opens a stream of native container statistics.
// The caller must close the returned stream.
func (c *Client) ContainerStats(ctx context.Context, opts container.StatsOptions) (*stream.Stats, error) {
	return c.containersAPI().Stats(ctx, opts)
}

// ContainerTop returns the processes running inside a container.
func (c *Client) ContainerTop(ctx context.Context, id string, opts container.TopOptions) (container.TopResponse, error) {
	return c.containersAPI().Top(ctx, id, opts)
}
