// Package secret contains the types of the Libpod secret API.
package secret

import (
	"time"

	"github.com/codifystudios/podkit/api/types/filters"
)

// CreateOptions configures a new secret.
type CreateOptions struct {
	Driver     string
	DriverOpts map[string]string
	Labels     map[string]string
	// Replace overwrites a secret with the same name.
	Replace bool
	// Ignore keeps an existing secret with the same name.
	Ignore bool
}

// ListOptions selects the secrets to list.
type ListOptions struct {
	Filters filters.Args
}

// InspectOptions configures inspecting a secret.
type InspectOptions struct {
	// ShowValue also returns the secret value. Do not log the result.
	ShowValue bool
}

// Summary describes a secret without its value.
type Summary struct {
	ID        string
	CreatedAt time.Time
	UpdatedAt time.Time
	Spec      Spec
}

// Details is a secret. Value is only set if it was requested.
type Details struct {
	Summary
	Value string `json:"SecretData"`
}

// Spec is the configuration of a secret.
type Spec struct {
	Name   string
	Driver Driver
	Labels map[string]string
}

// Driver stores the value of a secret.
type Driver struct {
	Name    string
	Options map[string]string
}
