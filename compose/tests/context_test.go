package compose_test

import (
	"archive/tar"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/compose"
	"github.com/codifystudios/podkit/compose/loader"
)

// sent builds the service app against a server that only lists the context.
func sent(t *testing.T, build string, files map[string]string) ([]string, error) {
	t.Helper()

	var names []string
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		archive := tar.NewReader(r.Body)
		for {
			header, err := archive.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			names = append(names, header.Name)
		}
		_, _ = w.Write([]byte(`{"stream":"` + strings.Repeat("a", 64) + `\n"}`))
	}))
	defer web.Close()
	cli, err := client.New(client.WithHost("tcp://" + web.Listener.Addr().String()))
	if err != nil {
		t.Fatal(err)
	}

	files["compose.yaml"] = "services:\n  app:\n    image: x\n    build: " + build + "\n"
	dir := write(t, files)
	if err := os.Symlink("keep.txt", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	p, err := loader.Load(loader.Options{Dir: dir, Environment: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = compose.New(cli).Build(t.Context(), p, compose.BuildOptions{})
	slices.Sort(names)
	return names, err
}

func TestBuildContextRules(t *testing.T) {
	names, err := sent(t, "{context: .}", map[string]string{
		"Containerfile": "FROM scratch\n",
		".containerignore": "# comment\n\n*.log\n**/tmp\nfile?.[ab]\n/root.txt\n" +
			"cache\n!cache/keep\nbuild/**\n",
		".dockerignore": "keep.txt\n",
		"keep.txt":      "",
		"x.log":         "",
		"sub/y.log":     "",
		"sub/tmp/z":     "",
		"file1.a":       "",
		"file1.c":       "",
		"root.txt":      "",
		"sub/root.txt":  "",
		"cache/drop":    "",
		"cache/keep":    "",
		"build/out":     "",
	})
	if err != nil {
		t.Fatal(err)
	}
	// .containerignore wins over .dockerignore, and only *.log at the top goes.
	want := []string{".containerignore", ".dockerignore", ".podkit-containerfile", "Containerfile", "build/",
		"cache/keep", "compose.yaml", "file1.c", "keep.txt", "link", "sub/", "sub/root.txt", "sub/y.log"}
	if !slices.Equal(names, want) {
		t.Errorf("context = %q\nwant      %q", names, want)
	}
}

func TestBuildContainerfiles(t *testing.T) {
	names, err := sent(t, "{context: ., dockerfile_inline: FROM scratch}", map[string]string{})
	if err != nil || !slices.Contains(names, ".podkit-containerfile") {
		t.Errorf("inline = %q, %v", names, err)
	}

	for name, tc := range map[string]struct {
		build, want string
		files       map[string]string
	}{
		"none":    {"{context: .}", "no Containerfile or Dockerfile", map[string]string{}},
		"named":   {"{context: ., dockerfile: Gone}", "Gone", map[string]string{}},
		"pattern": {"{context: .}", "invalid pattern", map[string]string{"Dockerfile": "FROM scratch", ".dockerignore": "[a\n"}},
	} {
		if _, err := sent(t, tc.build, tc.files); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}
