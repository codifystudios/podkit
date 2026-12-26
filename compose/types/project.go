// Package types is the model of a loaded Compose project.
package types

import (
	"strings"

	"go.yaml.in/yaml/v3"
)

// Project is a validated Compose project. Paths are absolute.
type Project struct {
	Name     string             `yaml:"name"`
	Dir      string             `yaml:"-"`
	Services map[string]Service `yaml:"services"`
	Networks map[string]Network `yaml:"networks,omitempty"`
	Volumes  map[string]Volume  `yaml:"volumes,omitempty"`
	Secrets  map[string]Secret  `yaml:"secrets,omitempty"`
	Configs  map[string]Secret  `yaml:"configs,omitempty"`
	// Inactive lists the services left out by their profiles.
	Inactive []string `yaml:"-"`
}

// Config renders the project as a Compose file, with all values resolved.
func (p *Project) Config() ([]byte, error) {
	var node yaml.Node
	if err := node.Encode(p); err != nil {
		return nil, err
	}
	escape(&node)
	return yaml.Marshal(&node)
}

// escape doubles the dollars of values, which would be interpolated otherwise.
func escape(n *yaml.Node) {
	switch n.Kind {
	case yaml.ScalarNode:
		n.Value = strings.ReplaceAll(n.Value, "$", "$$")
	case yaml.MappingNode:
		for i := 1; i < len(n.Content); i += 2 {
			escape(n.Content[i])
		}
	default:
		for _, child := range n.Content {
			escape(child)
		}
	}
}

// Network is a network of the project.
type Network struct {
	Name       string            `yaml:"name,omitempty"`
	Driver     string            `yaml:"driver,omitempty"`
	DriverOpts map[string]string `yaml:"driver_opts,omitempty"`
	External   Bool              `yaml:"external,omitempty"`
	Internal   Bool              `yaml:"internal,omitempty"`
	EnableIPv6 Bool              `yaml:"enable_ipv6,omitempty"`
	Labels     map[string]string `yaml:"labels,omitempty"`
	IPAM       IPAM              `yaml:"ipam,omitempty"`
}

// IPAM configures the addresses of a network.
type IPAM struct {
	Driver string     `yaml:"driver,omitempty"`
	Config []IPAMPool `yaml:"config,omitempty"`
}

// IPAMPool is one subnet.
type IPAMPool struct {
	Subnet  string `yaml:"subnet,omitempty"`
	Gateway string `yaml:"gateway,omitempty"`
	IPRange string `yaml:"ip_range,omitempty"`
}

// Volume is a named volume of the project.
type Volume struct {
	Name       string            `yaml:"name,omitempty"`
	Driver     string            `yaml:"driver,omitempty"`
	DriverOpts map[string]string `yaml:"driver_opts,omitempty"`
	External   Bool              `yaml:"external,omitempty"`
	Labels     map[string]string `yaml:"labels,omitempty"`
}

// Secret is a secret or config. Podman stores both as secrets.
type Secret struct {
	Name        string            `yaml:"name,omitempty"`
	File        string            `yaml:"file,omitempty"`
	Environment string            `yaml:"environment,omitempty"`
	Content     string            `yaml:"content,omitempty"`
	External    Bool              `yaml:"external,omitempty"`
	Labels      map[string]string `yaml:"labels,omitempty"`
	// Value holds the variable named by Environment.
	Value string `yaml:"-"`
}
