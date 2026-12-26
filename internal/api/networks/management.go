package networks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"github.com/codifystudios/podkit/api/types/network"
	"github.com/codifystudios/podkit/internal/query"
)

type netSpec struct {
	Name             string            `json:"name,omitempty"`
	Driver           string            `json:"driver,omitempty"`
	NetworkInterface string            `json:"network_interface,omitempty"`
	Subnets          []network.Subnet  `json:"subnets,omitempty"`
	Routes           []network.Route   `json:"routes,omitempty"`
	IPv6Enabled      bool              `json:"ipv6_enabled"`
	Internal         bool              `json:"internal"`
	DNSEnabled       bool              `json:"dns_enabled"`
	DNSServers       []string          `json:"network_dns_servers,omitempty"`
	Labels           map[string]string `json:"labels,omitempty"`
	Options          map[string]string `json:"options,omitempty"`
	IPAMOptions      map[string]string `json:"ipam_options,omitempty"`
}

// Create creates a network. DNS is enabled unless opts.DisableDNS is set.
func (c *Client) Create(ctx context.Context, opts network.CreateOptions) (network.Network, error) {
	var nw network.Network

	q := url.Values{}
	if opts.IgnoreIfExists {
		query.SetBool(q, "ignoreIfExists", true)
	}

	resp, err := c.backend.Post(ctx, "/libpod/networks/create", q, netSpec{
		Name:             opts.Name,
		Driver:           opts.Driver,
		NetworkInterface: opts.NetworkInterface,
		Subnets:          opts.Subnets,
		Routes:           opts.Routes,
		IPv6Enabled:      opts.IPv6Enabled,
		Internal:         opts.Internal,
		DNSEnabled:       !opts.DisableDNS,
		DNSServers:       opts.DNSServers,
		Labels:           opts.Labels,
		Options:          opts.Options,
		IPAMOptions:      opts.IPAMOptions,
	})
	if err != nil {
		return nw, err
	}
	if err := c.backend.DecodeResponse(resp, &nw); err != nil {
		return network.Network{}, err
	}
	return nw, nil
}

// Update changes the DNS servers of a network.
func (c *Client) Update(ctx context.Context, name string, opts network.UpdateOptions) error {
	resp, err := c.backend.Post(ctx, networkPath(name, "/update"), nil, opts)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}

// Remove removes a network. With opts.Force, attached containers and pods
// are removed as well.
func (c *Client) Remove(ctx context.Context, name string, opts network.RemoveOptions) error {
	q := url.Values{}
	if opts.Force {
		query.SetBool(q, "force", true)
	}

	resp, err := c.backend.Delete(ctx, networkPath(name, ""), q)
	if err != nil {
		return err
	}

	var reports []struct {
		Name string
		Err  json.RawMessage
	}
	if err := c.backend.DecodeResponse(resp, &reports); err != nil {
		return err
	}
	for _, report := range reports {
		if isSet(report.Err) {
			return fmt.Errorf("remove network %q: %s", report.Name, report.Err)
		}
	}
	return nil
}

// Connect attaches a container to a network.
func (c *Client) Connect(ctx context.Context, name, containerID string, opts network.ConnectOptions) error {
	body := struct {
		Container string `json:"container"`
		network.ConnectOptions
	}{containerID, opts}

	resp, err := c.backend.Post(ctx, networkPath(name, "/connect"), nil, body)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}

// Disconnect detaches a container from a network.
func (c *Client) Disconnect(ctx context.Context, name, containerID string, opts network.DisconnectOptions) error {
	body := struct {
		Container string
		Force     bool
	}{containerID, opts.Force}

	resp, err := c.backend.Post(ctx, networkPath(name, "/disconnect"), nil, body)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}

// Prune removes networks that no container uses. It requires opts.Confirm.
// Individual failures are returned together with the reports.
func (c *Client) Prune(ctx context.Context, opts network.PruneOptions) ([]network.PruneReport, error) {
	if !opts.Confirm {
		return nil, errors.New("network prune: explicit confirmation required")
	}

	q := url.Values{}
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Post(ctx, "/libpod/networks/prune", q, nil)
	if err != nil {
		return nil, err
	}

	var raw []struct {
		Name  string
		Error json.RawMessage
	}
	if err := c.backend.DecodeResponse(resp, &raw); err != nil {
		return nil, err
	}

	var errs []error
	reports := make([]network.PruneReport, 0, len(raw))
	for _, r := range raw {
		report := network.PruneReport{Name: r.Name}
		if isSet(r.Error) {
			report.Error = string(r.Error)
			errs = append(errs, fmt.Errorf("prune network %q: %s", r.Name, r.Error))
		}
		reports = append(reports, report)
	}
	return reports, errors.Join(errs...)
}

func isSet(value json.RawMessage) bool {
	value = bytes.TrimSpace(value)
	return len(value) > 0 && !bytes.Equal(value, []byte("null"))
}
