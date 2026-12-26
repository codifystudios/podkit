// Package upload streams multipart request bodies.
package upload

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"path"
)

// File is one file of a request.
type File struct {
	Name    string
	Content io.Reader
}

// Check rejects missing files and names the server would treat as equal.
func Check(files []File) error {
	if len(files) == 0 {
		return fmt.Errorf("at least one file is required")
	}
	seen := map[string]bool{}
	for _, f := range files {
		base := path.Base(f.Name)
		if f.Name == "" || f.Content == nil || seen[base] {
			return fmt.Errorf("file %q needs content and a unique name", f.Name)
		}
		seen[base] = true
	}
	return nil
}

// Multipart returns a body with an optional JSON part followed by the files,
// and its content type. The caller must close the body.
func Multipart(head []byte, files []File) (io.ReadCloser, string) {
	body, pipe := io.Pipe()
	form := multipart.NewWriter(pipe)
	contentType := form.FormDataContentType()

	go func() {
		pipe.CloseWithError(write(form, head, files))
	}()
	return body, contentType
}

func write(form *multipart.Writer, head []byte, files []File) error {
	if head != nil {
		header := textproto.MIMEHeader{}
		header.Set("Content-Type", "application/json")
		header.Set("Content-Disposition", `form-data; name="options"`)
		part, err := form.CreatePart(header)
		if err != nil {
			return err
		}
		if _, err := part.Write(head); err != nil {
			return err
		}
	}

	for _, f := range files {
		part, err := form.CreateFormFile("file", path.Base(f.Name))
		if err != nil {
			return err
		}
		if _, err := io.Copy(part, f.Content); err != nil {
			return fmt.Errorf("read %s: %w", f.Name, err)
		}
	}
	return form.Close()
}
