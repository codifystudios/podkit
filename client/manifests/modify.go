package manifests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path"

	"github.com/codifystudios/podkit/api/types/manifest"
)

type change struct {
	Operation string   `json:"operation"`
	Images    []string `json:"images,omitempty"`
	All       bool     `json:"all,omitempty"`
	manifest.Overrides
}

type artifactChange struct {
	change
	Type                *string           `json:"artifact_type,omitempty"`
	LayerType           string            `json:"artifact_layer_type,omitempty"`
	ConfigType          string            `json:"artifact_config_type,omitempty"`
	Config              string            `json:"artifact_config,omitempty"`
	ExcludeTitles       bool              `json:"artifact_exclude_titles,omitempty"`
	ArtifactAnnotations map[string]string `json:"artifact_annotations,omitempty"`
	ArtifactSubject     string            `json:"artifact_subject,omitempty"`
}

func (c *Client) modify(ctx context.Context, name string, opts manifest.RegistryOptions, contentType string, body io.Reader) (manifest.Report, error) {
	var report manifest.Report

	q, headers, err := registryRequest(opts)
	if err != nil {
		return report, err
	}
	headers.Set("Content-Type", contentType)

	resp, err := c.backend.DoRequest(ctx, http.MethodPut, listPath(name, ""), q, body, headers, true)
	if err != nil {
		return report, err
	}
	if resp.StatusCode == http.StatusConflict {
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return report, fmt.Errorf("read manifest report: %w", err)
		}
		// Only the successful part is of interest here.
		var partial struct {
			ID     string `json:"Id"`
			Images []string
			Files  []string
		}
		if json.Unmarshal(data, &partial) == nil {
			report = manifest.Report(partial)
		}
		resp.Body = io.NopCloser(bytes.NewReader(data))
		return report, c.backend.CheckResponse(resp)
	}

	var raw struct {
		ID     string `json:"Id"`
		Images []string
		Files  []string
	}
	err = c.backend.DecodeResponse(resp, &raw)
	return manifest.Report(raw), err
}

func (c *Client) change(ctx context.Context, name string, opts manifest.RegistryOptions, body change) (manifest.Report, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return manifest.Report{}, fmt.Errorf("encode manifest change: %w", err)
	}
	return c.modify(ctx, name, opts, "application/json", bytes.NewReader(data))
}

// Add adds images to a list.
func (c *Client) Add(ctx context.Context, name string, images []string, opts manifest.AddOptions) (manifest.Report, error) {
	if len(images) == 0 {
		return manifest.Report{}, errors.New("manifest add: at least one image is required")
	}
	return c.change(ctx, name, opts.RegistryOptions,
		change{Operation: "update", Images: images, All: opts.All, Overrides: opts.Overrides})
}

// RemoveImages removes images from a list by their digests.
func (c *Client) RemoveImages(ctx context.Context, name string, digests []string) (manifest.Report, error) {
	if len(digests) == 0 {
		return manifest.Report{}, errors.New("manifest remove: at least one digest is required")
	}
	return c.change(ctx, name, manifest.RegistryOptions{}, change{Operation: "remove", Images: digests})
}

// Annotate changes what a list records about the images with these digests.
// Without digests only the list itself can be annotated.
func (c *Client) Annotate(ctx context.Context, name string, digests []string, overrides manifest.Overrides) (manifest.Report, error) {
	return c.change(ctx, name, manifest.RegistryOptions{},
		change{Operation: "annotate", Images: digests, Overrides: overrides})
}

// AddArtifact uploads files and adds them to a list as one artifact.
func (c *Client) AddArtifact(ctx context.Context, name string, files []manifest.File, opts manifest.ArtifactOptions) (manifest.Report, error) {
	if len(files) == 0 {
		return manifest.Report{}, errors.New("manifest artifact: at least one file is required")
	}
	seen := map[string]bool{}
	for _, f := range files {
		base := path.Base(f.Name)
		if f.Name == "" || f.Content == nil || seen[base] {
			return manifest.Report{}, fmt.Errorf("manifest artifact: file %q needs content and a unique name", f.Name)
		}
		seen[base] = true
	}

	head, err := json.Marshal(artifactChange{
		change:              change{Operation: "update", Overrides: opts.Overrides},
		Type:                opts.Type,
		LayerType:           opts.LayerType,
		ConfigType:          opts.ConfigType,
		Config:              opts.Config,
		ExcludeTitles:       opts.ExcludeTitles,
		ArtifactAnnotations: opts.ArtifactAnnotations,
		ArtifactSubject:     opts.ArtifactSubject,
	})
	if err != nil {
		return manifest.Report{}, fmt.Errorf("encode manifest artifact: %w", err)
	}

	body, pipe := io.Pipe()
	defer body.Close()
	form := multipart.NewWriter(pipe)
	contentType := form.FormDataContentType()

	go func() {
		pipe.CloseWithError(writeParts(form, head, files))
	}()

	return c.modify(ctx, name, manifest.RegistryOptions{}, contentType, body)
}

func writeParts(form *multipart.Writer, head []byte, files []manifest.File) error {
	header := textproto.MIMEHeader{}
	header.Set("Content-Type", "application/json")
	header.Set("Content-Disposition", `form-data; name="options"`)
	part, err := form.CreatePart(header)
	if err != nil {
		return err
	}
	if _, err := part.Write(head); err != nil {
		return err
	}

	for _, f := range files {
		part, err := form.CreateFormFile("file", path.Base(f.Name))
		if err != nil {
			return err
		}
		if _, err := io.Copy(part, f.Content); err != nil {
			return fmt.Errorf("read %s: %w", f.Name, err)
		}
	}
	return form.Close()
}
