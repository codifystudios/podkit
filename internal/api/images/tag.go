package images

import (
	"context"
	"net/url"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

// Tag adds an additional name to a locally stored image.
//
// The source image can be identified by name or ID.
// The operation does not build or push the image.
func (c *Client) Tag(
	ctx context.Context,
	name string,
	opts image.TagOptions,
) error {
	q := make(url.Values)

	query.SetString(q, "repo", opts.Repository)
	query.SetString(q, "tag", opts.Tag)

	path := "/libpod/images/" +
		apiclient.EscapePath(name) +
		"/tag"

	resp, err := c.backend.Post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}
