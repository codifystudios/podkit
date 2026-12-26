package image

import "github.com/codifystudios/podkit/api/types/common"

// HistoryEntry describes an entry in an image's build history.
type HistoryEntry struct {
	// ID identifies the history entry as reported by the server.
	ID string `json:"Id"`

	// Created is the creation time.
	Created common.Timestamp `json:"Created"`

	// CreatedBy describes the instruction that created the entry.
	CreatedBy string `json:"CreatedBy"`

	// Tags contains associated image tags.
	Tags []string `json:"Tags"`

	// Size is the reported size in bytes.
	Size int64 `json:"Size"`

	// Comment contains additional history metadata.
	Comment string `json:"Comment"`
}
