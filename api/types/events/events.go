// Package events contains the types of the Libpod event stream.
package events

import (
	"github.com/codifystudios/podkit/api/types/common"
	"github.com/codifystudios/podkit/api/types/filters"
)

// Event describes something that happened to a Podman object.
type Event struct {
	Type   string
	Action string
	Actor  Actor

	Time         common.Timestamp `json:"time"`
	TimeNano     int64            `json:"timeNano"`
	HealthStatus string           `json:",omitempty"`
}

// Actor is the object an event refers to.
type Actor struct {
	ID         string
	Attributes map[string]string
}

// Options selects the events to read.
type Options struct {
	// Since and Until accept Unix timestamps or RFC 3339 times.
	Since   string
	Until   string
	Filters filters.Args

	// NoStream ends the stream after the events recorded so far.
	NoStream bool
}
