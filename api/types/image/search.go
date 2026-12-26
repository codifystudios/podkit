package image

import (
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/registry"
)

// SearchOptions configures a registry search.
type SearchOptions struct {
	// Auth contains optional registry credentials.
	Auth *registry.AuthConfig

	// Limit caps the results per registry. Zero uses the server default.
	Limit int

	// Filters such as is-official or stars. Only the first value of a key is
	// used.
	Filters filters.Args

	// ListTags returns the tags of the repository named by the term.
	ListTags bool

	TLSVerify *bool
}

// SearchResult is one image found in a registry.
type SearchResult struct {
	Index       string
	Name        string
	Description string
	Stars       int
	// Official and Automated are "[OK]" or empty.
	Official  string
	Automated string
	// Tag is set when listing tags.
	Tag string
}
