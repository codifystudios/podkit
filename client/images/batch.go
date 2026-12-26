package images

import (
	"context"
	"errors"
	"net/url"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/internal/query"
)

// RemoveMany removes several images, or all of them with opts.All. Failed
// removals are returned as an error together with the report.
func (c *Client) RemoveMany(ctx context.Context, names []string, opts image.RemoveManyOptions) (image.RemoveReport, error) {
	switch {
	case opts.All && len(names) > 0:
		return image.RemoveReport{}, errors.New("image removal: All excludes names")
	case opts.All && !opts.Confirm:
		return image.RemoveReport{}, errors.New("removing all images requires Confirm")
	case !opts.All && len(names) == 0:
		return image.RemoveReport{}, errors.New("image removal needs names")
	}

	q := url.Values{}
	query.SetStrings(q, "images", names)
	query.SetBool(q, "all", opts.All)
	query.SetBool(q, "force", opts.Force)
	query.SetBool(q, "ignore", opts.Ignore)
	query.SetBool(q, "lookupManifest", opts.LookupManifest)
	query.SetBool(q, "noprune", opts.NoPrune)

	resp, err := c.backend.Delete(ctx, "/libpod/images/remove", q)
	if err != nil {
		return image.RemoveReport{}, err
	}

	var result image.RemoveReport
	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return image.RemoveReport{}, err
	}
	var errs []error
	for _, message := range result.Errors {
		errs = append(errs, errors.New("image removal: "+message))
	}
	return result, errors.Join(errs...)
}
