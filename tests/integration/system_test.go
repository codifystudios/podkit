//go:build integration

package integration_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/events"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/system"
)

func TestSystemQueries(t *testing.T) {
	ctx, cli := newClient(t)

	info, err := cli.System().Info(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if info.Host.CPUs == 0 || info.Host.MemTotal == 0 || info.Store.Root == "" || info.Version.Version == "" {
		t.Errorf("incomplete info: %+v", info)
	}

	v, err := cli.System().Version(ctx)
	if err != nil {
		t.Fatal(err)
	}
	h := info.Host
	if h.BuildahVersion == "" || h.DatabaseBackend == "" || len(h.CgroupControllers) == 0 ||
		h.Security.Rootless && len(h.IDMappings.UIDMap) == 0 ||
		h.NetworkBackendInfo.DNS.Version == "" || h.RemoteSocket == nil || h.Pasta.Executable == "" || atLeast(t, cli, 6, 2) && h.OCIRuntime.Features == "" ||
		h.Security.Capabilities == "" || info.Store.GraphStatus["Backing Filesystem"] == "" || info.Store.ImageCopyTmpDir == "" {
		t.Errorf("host = %+v, store = %+v", h, info.Store)
	}

	if v.Version != info.Version.Version || v.APIVersion == "" || len(v.Components) == 0 {
		t.Errorf("incomplete version: %+v", v)
	}

	du, err := cli.System().DiskUsage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(du.Images) > 0 && du.Images[0].ImageID == "" {
		t.Errorf("incomplete disk usage: %+v", du.Images[0])
	}

	// Without Repair the check only reads.
	if _, err := cli.System().Check(ctx, system.CheckOptions{Quick: true}); err != nil {
		t.Fatal(err)
	}
}

func TestEventStream(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	name := randName(t)
	stream, err := cli.System().Events(ctx, events.Options{
		Since:   strconv.FormatInt(time.Now().Unix(), 10),
		Filters: filters.Args{"container": {name}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	newCtr(ctx, t, cli, container.CreateSpec{Name: name})

	for {
		ev, err := stream.Next()
		if err != nil {
			t.Fatal(err)
		}
		if ev.Type == "container" && ev.Action == "create" {
			if ev.Actor.Attributes["name"] != name || ev.Actor.ID == "" || ev.Time.IsZero() {
				t.Errorf("unexpected event: %+v", ev)
			}
			return
		}
	}
}
