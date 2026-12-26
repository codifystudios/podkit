package container

import (
	"strconv"

	"github.com/codifystudios/podkit/api/types/image"
)

// ChangeKind identifies the type of a filesystem change.
type ChangeKind int

const (
	// ChangeModified indicates a modified filesystem entry.
	ChangeModified ChangeKind = iota

	// ChangeAdded indicates an added filesystem entry.
	ChangeAdded

	// ChangeDeleted indicates a deleted filesystem entry.
	ChangeDeleted
)

// String returns the human-readable change kind.
func (k ChangeKind) String() string {
	switch k {
	case ChangeModified:
		return "modified"
	case ChangeAdded:
		return "added"
	case ChangeDeleted:
		return "deleted"
	default:
		return "unknown(" + strconv.Itoa(int(k)) + ")"
	}
}

// DiffOptions configures listing filesystem changes.
type DiffOptions struct {
	// Parent is the layer to compare with. Empty means the image.
	Parent string
	Type   image.ChangesType
}

// Change describes a change to the container filesystem.
type Change struct {
	Path string     `json:"Path"`
	Kind ChangeKind `json:"Kind"`
}
