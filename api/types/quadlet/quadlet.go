// Package quadlet contains the types of the Libpod Quadlet API.
package quadlet

import (
	"io"

	"github.com/codifystudios/podkit/api/types/filters"
)

// ListOptions selects the Quadlets to list.
type ListOptions struct {
	Filters filters.Args
}

// Summary describes an installed Quadlet.
type Summary struct {
	Name     string
	UnitName string
	Path     string
	Status   string
	App      string
	Pod      string
}

// File is uploaded as part of an installation.
type File struct {
	Name    string
	Content io.Reader
}

// InstallOptions configures installing Quadlets.
type InstallOptions struct {
	Replace     bool
	Application string
	// ReloadSystemd defaults to true.
	ReloadSystemd *bool
}

// InstallReport maps the uploaded file names to their installed paths.
type InstallReport struct {
	Installed map[string]string
}

// RemoveOptions configures removing Quadlets.
type RemoveOptions struct {
	// Force also removes running Quadlets.
	Force  bool
	Ignore bool
	// Recursive removes the files of an application.
	Recursive bool
	// ReloadSystemd defaults to true.
	ReloadSystemd *bool
	// All removes every Quadlet. It requires Confirm and no names.
	All     bool
	Confirm bool
}
