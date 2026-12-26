// Package container contains the types of the container API.
package container

import (
	"io/fs"
	"time"
)

// PathStat describes a file inside a container.
type PathStat struct {
	Name       string      `json:"name"`
	Size       int64       `json:"size"`
	Mode       fs.FileMode `json:"mode"`
	ModTime    time.Time   `json:"mtime"`
	LinkTarget string      `json:"linkTarget"`
}

// CopyOptions configures copying an archive into a container.
type CopyOptions struct {
	// Chown gives the copied files to the main user of the container instead
	// of keeping the ownership stored in the archive. The server default is
	// true.
	Chown *bool

	// NoOverwriteDirNonDir refuses to replace a directory with a file and
	// the other way around.
	NoOverwriteDirNonDir bool

	// Rename maps names in the archive to new names.
	Rename map[string]string
}
