package images

import (
	"context"
	"net/url"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

// Resolve returns the fully qualified references a short name may stand for,
// in the order they would be tried.
func (c *Client) Resolve(ctx context.Context, name string) ([]string, error) {
	var report struct{ Names []string }
	err := c.get(ctx, "/libpod/images/"+apiclient.EscapePath(name)+"/resolve", nil, &report)
	return report.Names, err
}

// Tree returns the layer tree of an image as printable text.
func (c *Client) Tree(ctx context.Context, name string, opts image.TreeOptions) (string, error) {
	q := url.Values{}
	query.SetBool(q, "whatrequires", opts.WhatRequires)

	var report struct{ Tree string }
	err := c.get(ctx, "/libpod/images/"+apiclient.EscapePath(name)+"/tree", q, &report)
	return report.Tree, err
}

// Changes lists the files an image adds, modifies or deletes.
func (c *Client) Changes(ctx context.Context, name string, opts image.ChangesOptions) ([]container.Change, error) {
	q := url.Values{}
	query.SetString(q, "parent", opts.Parent)
	query.SetString(q, "diffType", string(opts.Type))

	var changes []container.Change
	err := c.get(ctx, "/libpod/images/"+apiclient.EscapePath(name)+"/changes", q, &changes)
	return changes, err
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	resp, err := c.backend.Get(ctx, path, q)
	if err != nil {
		return err
	}
	return c.backend.DecodeResponse(resp, out)
}
