package images

import (
	"io"
	"maps"
	"mime/multipart"
	"slices"
)

// multipartBuild streams the main context followed by the named ones.
func multipartBuild(main io.Reader, contexts map[string]io.Reader) (io.ReadCloser, string) {
	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)

	go func() {
		add := func(field, file string, content io.Reader) error {
			part, err := form.CreateFormFile(field, file)
			if err == nil {
				_, err = io.Copy(part, content)
			}
			return err
		}
		var err error
		if main != nil {
			err = add("MainContext", "MainContext.tar", main)
		}
		for _, name := range slices.Sorted(maps.Keys(contexts)) {
			if err == nil {
				err = add("build-context-"+name, name, contexts[name])
			}
		}
		if err == nil {
			err = form.Close()
		}
		writer.CloseWithError(err)
	}()

	return reader, form.FormDataContentType()
}
