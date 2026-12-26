package client

import (
	"encoding/json"
	"fmt"
	"strings"
)

// APIError represents an unsuccessful response from the Podman API.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Message    string
	Cause      string
	Body       string
}

// Error returns the message and cause of the server.
func (e *APIError) Error() string {
	message := e.Message

	if message == "" {
		message = e.Body
	}

	if e.Cause != "" && e.Cause != message {
		if message != "" {
			message += ": "
		}
		message += e.Cause
	}

	if message == "" {
		return fmt.Sprintf(
			"%s %s: status %d",
			e.Method, e.Path, e.StatusCode,
		)
	}

	return fmt.Sprintf(
		"%s %s: status %d: %s",
		e.Method, e.Path, e.StatusCode, message,
	)
}

func newAPIError(status int, method, path string, body []byte) *APIError {
	e := &APIError{
		StatusCode: status,
		Method:     method,
		Path:       path,
		Body:       strings.TrimSpace(string(body)),
	}

	var response struct {
		Message string `json:"message"`
		Cause   string `json:"cause"`
		// Pod actions report failed containers instead of a message.
		Errs []json.RawMessage
		// Manifest changes use their own key.
		Errors []json.RawMessage
	}

	if json.Unmarshal(body, &response) == nil {
		e.Message = response.Message
		e.Cause = response.Cause
		if e.Message == "" && len(response.Errs) > 0 {
			e.Message = containerErrors(response.Errs)
		}
		if e.Message == "" && len(response.Errors) > 0 {
			e.Message = itemErrors(response.Errors)
		}
	}

	return e
}

// HTTPStatusCode returns the response status code.
func (e *APIError) HTTPStatusCode() int {
	return e.StatusCode
}

// Some errors may arrive as empty objects, which leaves only their number.
func containerErrors(errs []json.RawMessage) string {
	return joinErrors("container(s)", errs)
}

func itemErrors(errs []json.RawMessage) string {
	return joinErrors("item(s)", errs)
}

func joinErrors(kind string, errs []json.RawMessage) string {
	var texts []string
	for _, raw := range errs {
		var text string
		if json.Unmarshal(raw, &text) == nil && text != "" {
			texts = append(texts, text)
		}
	}

	message := fmt.Sprintf("%d %s failed", len(errs), kind)
	if len(texts) > 0 {
		message += ": " + strings.Join(texts, "; ")
	}
	return message
}
