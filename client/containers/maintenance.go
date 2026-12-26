package containers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/pkg/jsonstream"
)

// Init prepares a created container without starting its process. A container
// in the wrong state is reported as an API error with status 304.
func (c *Client) Init(ctx context.Context, id string) error {
	return c.action(ctx, id, "init", nil)
}

// Commit creates an image from a container and returns the image ID.
func (c *Client) Commit(ctx context.Context, id string, opts container.CommitOptions) (string, error) {
	q := url.Values{}
	q.Set("container", id)
	query.SetString(q, "repo", opts.Repository)
	query.SetString(q, "tag", opts.Tag)
	query.SetString(q, "author", opts.Author)
	query.SetString(q, "comment", opts.Comment)
	query.SetString(q, "format", opts.Format)
	query.SetStrings(q, "changes", opts.Changes)
	query.SetOptionalBool(q, "pause", opts.Pause)
	if opts.Squash {
		query.SetBool(q, "squash", true)
	}

	var body any
	if opts.Config != nil {
		body = opts.Config
	}
	if opts.Progress != nil {
		query.SetBool(q, "stream", true)
	}

	resp, err := c.backend.Post(ctx, "/libpod/commit", q, body)
	if err != nil {
		return "", err
	}
	if opts.Progress != nil {
		return c.commitProgress(resp, opts.Progress)
	}

	var created struct {
		ID string `json:"Id"`
	}
	err = c.backend.DecodeResponse(resp, &created)
	return created.ID, err
}

// The last message of a commit stream holds the image ID.
func (c *Client) commitProgress(resp *http.Response, w io.Writer) (string, error) {
	if err := c.backend.CheckResponse(resp); err != nil {
		return "", err
	}
	defer resp.Body.Close()

	type message struct {
		Stream string `json:"stream"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"errorDetail"`
		Text string `json:"error"`
	}
	dec := jsonstream.NewDecoder[message](resp.Body)
	last := ""
	for {
		m, err := dec.Decode()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		if m.Error != nil {
			return "", fmt.Errorf("commit: %s", m.Error.Message)
		}
		if m.Text != "" {
			return "", fmt.Errorf("commit: %s", m.Text)
		}
		if _, err := io.WriteString(w, last); err != nil {
			return "", err
		}
		last = m.Stream
	}
	if last == "" {
		return "", errors.New("commit: stream ended without an image ID")
	}
	return strings.TrimSuffix(last, "\n"), nil
}

// Mount mounts the root filesystem of a container on the Podman host and
// returns the path. Rootless services can only do this for some drivers.
func (c *Client) Mount(ctx context.Context, id string) (string, error) {
	resp, err := c.backend.Post(ctx, "/libpod/containers/"+apiclient.EscapePath(id)+"/mount", nil, nil)
	if err != nil {
		return "", err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return "", err
	}
	defer resp.Body.Close()

	path, err := io.ReadAll(resp.Body)
	return strings.TrimSuffix(string(path), "\n"), err
}

// Unmount unmounts the root filesystem of a container.
func (c *Client) Unmount(ctx context.Context, id string) error {
	return c.action(ctx, id, "unmount", nil)
}

// Mounted returns the mount paths of mounted containers by ID.
func (c *Client) Mounted(ctx context.Context) (map[string]string, error) {
	resp, err := c.backend.Get(ctx, "/libpod/containers/showmounted", nil)
	if err != nil {
		return nil, err
	}

	var paths map[string]string
	err = c.backend.DecodeResponse(resp, &paths)
	return paths, err
}

// Prune removes stopped containers. It requires opts.Confirm.
// Individual failures are returned together with the reports.
func (c *Client) Prune(ctx context.Context, opts container.PruneOptions) ([]container.PruneReport, error) {
	if !opts.Confirm {
		return nil, errors.New("container prune: explicit confirmation required")
	}

	q := url.Values{}
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Post(ctx, "/libpod/containers/prune", q, nil)
	if err != nil {
		return nil, err
	}

	var raw []struct {
		ID   string `json:"Id"`
		Size uint64
		Err  string
	}
	if err := c.backend.DecodeResponse(resp, &raw); err != nil {
		return nil, err
	}

	var errs []error
	reports := make([]container.PruneReport, 0, len(raw))
	for _, r := range raw {
		reports = append(reports, container.PruneReport{ID: r.ID, Size: r.Size, Error: r.Err})
		if r.Err != "" {
			errs = append(errs, fmt.Errorf("prune container %q: %s", r.ID, r.Err))
		}
	}
	return reports, errors.Join(errs...)
}

func checkpointQuery(opts container.CheckpointOptions) url.Values {
	q := url.Values{}
	for key, on := range map[string]bool{
		"keep":           opts.Keep,
		"leaveRunning":   opts.LeaveRunning,
		"tcpEstablished": opts.TCPEstablished,
		"ignoreRootFS":   opts.IgnoreRootFS,
		"fileLocks":      opts.FileLocks,
		"preCheckpoint":  opts.PreCheckpoint,
		"withPrevious":   opts.WithPrevious,
		"printStats":     opts.PrintStats,
	} {
		if on {
			query.SetBool(q, key, true)
		}
	}
	query.SetString(q, "createImage", opts.CreateImage)
	return q
}

// Checkpoint saves the process state of a running container on the host.
func (c *Client) Checkpoint(ctx context.Context, id string, opts container.CheckpointOptions) (container.CheckpointReport, error) {
	var report container.CheckpointReport

	resp, err := c.backend.Post(ctx, "/libpod/containers/"+apiclient.EscapePath(id)+"/checkpoint", checkpointQuery(opts), nil)
	if err != nil {
		return report, err
	}
	err = c.backend.DecodeResponse(resp, &report)
	return report, err
}

// CheckpointExport checkpoints a container and returns the result as an
// archive. The caller must close the returned reader.
func (c *Client) CheckpointExport(ctx context.Context, id string, opts container.CheckpointOptions) (io.ReadCloser, error) {
	q := checkpointQuery(opts)
	query.SetBool(q, "export", true)

	resp, err := c.backend.DoRequest(ctx, http.MethodPost, "/libpod/containers/"+apiclient.EscapePath(id)+"/checkpoint", q, nil, nil, true)
	if err != nil {
		return nil, err
	}
	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func restoreQuery(opts container.RestoreOptions) url.Values {
	q := url.Values{}
	for key, on := range map[string]bool{
		"keep":            opts.Keep,
		"tcpEstablished":  opts.TCPEstablished,
		"tcpClose":        opts.TCPClose,
		"ignoreRootFS":    opts.IgnoreRootFS,
		"ignoreVolumes":   opts.IgnoreVolumes,
		"ignoreStaticIP":  opts.IgnoreStaticIP,
		"ignoreStaticMAC": opts.IgnoreStaticMAC,
		"fileLocks":       opts.FileLocks,
		"printStats":      opts.PrintStats,
	} {
		if on {
			query.SetBool(q, key, true)
		}
	}
	query.SetString(q, "name", opts.Name)
	query.SetString(q, "pod", opts.Pod)
	query.SetString(q, "publishPorts", strings.Join(opts.PublishPorts, " "))
	return q
}

// Restore resumes a checkpointed container, or creates one from a checkpoint
// image when id names an image.
func (c *Client) Restore(ctx context.Context, id string, opts container.RestoreOptions) (container.CheckpointReport, error) {
	var report container.CheckpointReport

	resp, err := c.backend.Post(ctx, "/libpod/containers/"+apiclient.EscapePath(id)+"/restore", restoreQuery(opts), nil)
	if err != nil {
		return report, err
	}
	err = c.backend.DecodeResponse(resp, &report)
	return report, err
}

// RestoreImport restores a container from a checkpoint archive.
func (c *Client) RestoreImport(ctx context.Context, archive io.Reader, opts container.RestoreOptions) (container.CheckpointReport, error) {
	var report container.CheckpointReport
	if archive == nil {
		return report, errors.New("container restore: archive must not be nil")
	}

	q := restoreQuery(opts)
	query.SetBool(q, "import", true)

	headers := http.Header{}
	headers.Set("Content-Type", "application/x-tar")

	resp, err := c.backend.DoRequest(ctx, http.MethodPost, "/libpod/containers/import/restore", q, archive, headers, true)
	if err != nil {
		return report, err
	}
	err = c.backend.DecodeResponse(resp, &report)
	return report, err
}

// UsageStream reads usage samples of a single container.
// Next must not be called concurrently.
type UsageStream struct {
	body io.ReadCloser
	dec  *jsonstream.Decoder[json.RawMessage]
}

// Next returns the next sample, or io.EOF after the last one.
func (s *UsageStream) Next() (container.Usage, error) {
	var usage container.Usage
	raw, err := s.dec.Decode()
	if err != nil {
		return usage, err
	}
	err = json.Unmarshal(raw, &usage)
	return usage, err
}

// Close closes the underlying stream.
func (s *UsageStream) Close() error {
	return s.body.Close()
}

// Usage reads the resource usage of one container. Without Stream a single
// sample is returned.
func (c *Client) Usage(ctx context.Context, id string, opts container.UsageOptions) (*UsageStream, error) {
	q := url.Values{}
	query.SetBool(q, "stream", opts.Stream)
	if opts.OneShot {
		query.SetBool(q, "one-shot", true)
	}

	resp, err := c.backend.Get(ctx, "/libpod/containers/"+apiclient.EscapePath(id)+"/stats", q)
	if err != nil {
		return nil, err
	}
	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}
	return &UsageStream{body: resp.Body, dec: jsonstream.NewDecoder[json.RawMessage](resp.Body)}, nil
}
