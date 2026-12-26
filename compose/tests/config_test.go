package compose_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/compose"
	"github.com/codifystudios/podkit/compose/loader"
)

func TestConfigLoadsAgain(t *testing.T) {
	env := map[string]string{"TOKEN": "t$x"}
	for name, content := range map[string]string{
		"everything": everything,
		"escapes": `
services:
  a:
    image: a
    command: []
    entrypoint: []
    environment: {MARK: "$$MARK", N: "0755", NO: "null"}
    healthcheck: {test: echo $$HOME}
    secrets: [{source: s, mode: 0400}]
  b: {image: b}
secrets: {s: {environment: TOKEN}}
`,
	} {
		first, err := loader.Load(loader.Options{Dir: write(t, map[string]string{"compose.yaml": content}), Name: "p", Environment: env})
		if err != nil {
			t.Fatal(err)
		}
		printed, err := first.Config()
		if err != nil {
			t.Fatal(err)
		}
		second, err := loader.Load(loader.Options{Dir: write(t, map[string]string{"compose.yaml": string(printed)}), Environment: env})
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, printed)
		}
		second.Dir = first.Dir
		a, _ := json.Marshal(first)
		b, _ := json.Marshal(second)
		if string(a) != string(b) {
			t.Errorf("%s changed:\n%s\n%s\n%s", name, a, b, printed)
		}
	}
}

// registry pretends to hold an image only after it was pulled.
type registryFake struct {
	recorder
	present bool
}

func (r *registryFake) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path
	switch {
	case strings.HasSuffix(path, "/images/pull"):
		r.present = true
		w.Write([]byte(`{"id":"abc","images":["abc"]}`))
	case strings.HasSuffix(path, "/exists") && strings.Contains(path, "/images/") && !r.present:
		w.WriteHeader(http.StatusNotFound)
	default:
		r.recorder.ServeHTTP(w, req)
	}
}

// A pull must not change the hash, or the next run replaces the container.
func TestHashIgnoresTheSpellingOfTheImage(t *testing.T) {
	server := &registryFake{recorder: recorder{created: map[string][]map[string]any{}}}
	web := httptest.NewServer(server)
	defer web.Close()
	cli, err := client.New(client.WithHost("tcp://" + web.Listener.Addr().String()))
	if err != nil {
		t.Fatal(err)
	}
	p, err := loader.Load(loader.Options{
		Dir: write(t, map[string]string{"compose.yaml": "services: {a: {image: nginx}}"}), Name: "p", Environment: map[string]string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := compose.New(cli).Up(t.Context(), p, compose.UpOptions{NoStart: true}); err != nil {
			t.Fatal(err)
		}
	}

	created := server.created["containers"]
	hash := func(i int) any { return created[i]["labels"].(map[string]any)[compose.LabelHash] }
	if created[0]["image"] != "docker.io/library/nginx:latest" || created[1]["image"] != "nginx" || hash(0) != hash(1) {
		t.Errorf("first = %v %v, second = %v %v", created[0]["image"], hash(0), created[1]["image"], hash(1))
	}
}
