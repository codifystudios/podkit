// Package registryauth encodes registry credentials into headers.
package registryauth

import (
	"net/http"

	"github.com/codifystudios/podkit/api/types/registry"
)

// Header returns request headers carrying auth, which may be nil.
func Header(auth *registry.AuthConfig) (http.Header, error) {
	headers := http.Header{}
	value, err := Encode(auth)
	if err != nil {
		return nil, err
	}
	if value != "" {
		headers.Set(HeaderName, value)
	}
	return headers, nil
}
