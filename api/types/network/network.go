// Package network contains the types of the network API.
package network

import (
	"time"

	"github.com/codifystudios/podkit/api/types/filters"
)

// Network describes a Podman network.
type Network struct {
	Name             string            `json:"name"`
	ID               string            `json:"id"`
	Driver           string            `json:"driver"`
	NetworkInterface string            `json:"network_interface,omitempty"`
	Created          time.Time         `json:"created"`
	Subnets          []Subnet          `json:"subnets,omitempty"`
	Routes           []Route           `json:"routes,omitempty"`
	IPv6Enabled      bool              `json:"ipv6_enabled"`
	Internal         bool              `json:"internal"`
	DNSEnabled       bool              `json:"dns_enabled"`
	DNSServers       []string          `json:"network_dns_servers,omitempty"`
	Labels           map[string]string `json:"labels,omitempty"`
	Options          map[string]string `json:"options,omitempty"`
	IPAMOptions      map[string]string `json:"ipam_options,omitempty"`
}

// Subnet describes an address range of a network.
type Subnet struct {
	Subnet     string      `json:"subnet"`
	Gateway    string      `json:"gateway,omitempty"`
	LeaseRange *LeaseRange `json:"lease_range,omitempty"`
}

// LeaseRange restricts the addresses handed out within a subnet.
type LeaseRange struct {
	StartIP string `json:"start_ip,omitempty"`
	EndIP   string `json:"end_ip,omitempty"`
}

// Route describes a static route added to containers of a network.
type Route struct {
	Destination string  `json:"destination"`
	Gateway     string  `json:"gateway,omitempty"`
	Metric      *uint32 `json:"metric,omitempty"`
	RouteType   string  `json:"route_type,omitempty"`
}

// Inspect describes a network and the containers attached to it.
type Inspect struct {
	Network

	Containers map[string]ContainerInfo `json:"containers"`
}

// ContainerInfo describes a container attached to a network.
type ContainerInfo struct {
	Name       string               `json:"name"`
	Interfaces map[string]Interface `json:"interfaces,omitempty"`
}

// Interface describes a network interface of a container.
type Interface struct {
	Subnets    []Address `json:"subnets,omitempty"`
	MACAddress string    `json:"mac_address"`
}

// Address is an assigned address with its gateway.
type Address struct {
	IPNet   string `json:"ipnet"`
	Gateway string `json:"gateway,omitempty"`
}

// CreateOptions configures a new network.
type CreateOptions struct {
	Name   string
	Driver string

	// DisableDNS turns off name resolution between containers.
	// DNS is enabled by default.
	DisableDNS bool

	Internal         bool
	IPv6Enabled      bool
	NetworkInterface string
	Subnets          []Subnet
	Routes           []Route
	DNSServers       []string
	Labels           map[string]string
	Options          map[string]string
	IPAMOptions      map[string]string

	// IgnoreIfExists returns the existing network instead of a conflict.
	IgnoreIfExists bool
}

// ListOptions configures network listing.
type ListOptions struct {
	Filters filters.Args
}

// UpdateOptions changes the DNS servers of a network.
type UpdateOptions struct {
	AddDNSServers    []string `json:"add_dns_servers,omitempty"`
	RemoveDNSServers []string `json:"remove_dns_servers,omitempty"`
}

// RemoveOptions configures network removal.
type RemoveOptions struct {
	// Force also removes containers and pods attached to the network.
	Force bool
}

// ConnectOptions configures how a container joins a network.
type ConnectOptions struct {
	Aliases       []string          `json:"aliases,omitempty"`
	StaticIPs     []string          `json:"static_ips,omitempty"`
	StaticMAC     string            `json:"static_mac,omitempty"`
	InterfaceName string            `json:"interface_name,omitempty"`
	Options       map[string]string `json:"options,omitempty"`
}

// DisconnectOptions configures how a container leaves a network.
type DisconnectOptions struct {
	Force bool
}

// PruneOptions configures the removal of unused networks.
type PruneOptions struct {
	// Confirm must be true because pruning is destructive.
	Confirm bool
	Filters filters.Args
}

// PruneReport describes one pruned network.
type PruneReport struct {
	Name string
	// Error is set if the network could not be removed.
	Error string
}
