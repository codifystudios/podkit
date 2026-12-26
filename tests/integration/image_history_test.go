//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/errdefs"
)

func rawGet(ctx context.Context, t *testing.T, cli *client.Client, path string, dst any) {
	t.Helper()

	socket := strings.TrimPrefix(cli.Host(), "unix://")
	raw := http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		},
	}}
	defer raw.CloseIdleConnections()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/v"+cli.ClientVersion()+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := raw.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		t.Fatal(err)
	}
}

func TestImageHistory(t *testing.T) {
	ctx, cli := newClient(t)
	checkImages(ctx, t, cli)

	reference := "localhost/" + randName(t) + ":latest"
	id := buildImage(ctx, t, cli, reference)

	var native []image.HistoryEntry
	rawGet(ctx, t, cli, "/libpod/images/"+url.PathEscape(reference)+"/history", &native)
	if len(native) < 2 {
		t.Fatalf("want a multi-entry history, got %d entries", len(native))
	}

	for _, name := range []string{reference, id} {
		history, err := cli.Images().History(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(history, native) {
			t.Errorf("history of %s = %+v, want %+v", name, history, native)
		}
	}

	if _, err := cli.Images().History(ctx, reference+"-missing"); !errdefs.IsNotFound(err) {
		t.Errorf("history of missing image: %v", err)
	}
}
