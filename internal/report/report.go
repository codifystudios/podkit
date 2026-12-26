// Package report reads the errors Podman embeds in successful responses.
package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// Text returns the message of an embedded error, or "" if there is none.
// Some errors arrive as empty objects and carry no message.
func Text(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	return "failed without a message"
}

// List joins the errors of a list.
func List(what string, raws []json.RawMessage) error {
	var errs []error
	for _, raw := range raws {
		if text := Text(raw); text != "" {
			errs = append(errs, fmt.Errorf("%s: %s", what, text))
		}
	}
	return errors.Join(errs...)
}

// Map joins the errors of a map keyed by name or ID.
func Map(what string, raws map[string]json.RawMessage) error {
	var errs []error
	for _, key := range slices.Sorted(maps.Keys(raws)) {
		if text := Text(raws[key]); text != "" {
			errs = append(errs, fmt.Errorf("%s %q: %s", what, key, text))
		}
	}
	return errors.Join(errs...)
}
