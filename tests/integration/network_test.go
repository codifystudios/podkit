//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/network"
)

func TestNetworkDNSAndLifecycle(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	name := randName(t)
	label := filters.Args{"label": {"io.podkit.test=" + name}}

	created, err := cli.Networks().Create(ctx, network.CreateOptions{
		Name:   name,
		Labels: map[string]string{"io.podkit.test": name},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		exists, err := cli.Networks().Exists(cleanupCtx, name)
		if err == nil && exists {
			err = cli.Networks().Remove(cleanupCtx, name, network.RemoveOptions{})
		}
		if err != nil {
			t.Errorf("remove network %s: %v", name, err)
		}
	})

	if !created.DNSEnabled {
		t.Error("DNS is not enabled by default")
	}

	onNet := func(command ...string) container.CreateSpec {
		return container.CreateSpec{
			Command:  command,
			NetNS:    &container.Namespace{Mode: "bridge"},
			Networks: map[string]container.NetworkOptions{name: {}},
		}
	}

	server := onNet("sh", "-c", "echo podkit > /tmp/index.html && httpd -f -p 8080 -h /tmp")
	server.Name = name + "-server"
	serverID := newCtr(ctx, t, cli, server)
	if err := cli.Containers().Start(ctx, serverID); err != nil {
		t.Fatal(err)
	}

	lookup := "for i in $(seq 20); do wget -qO- http://" + server.Name + ":8080/ | grep -q podkit && exit 0; sleep 0.5; done; exit 1"
	if code := run(ctx, t, cli, onNet("sh", "-c", lookup)); code != 0 {
		t.Errorf("container name did not resolve, exit code %d", code)
	}

	inspect, err := cli.Networks().Inspect(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, attached := inspect.Containers[serverID]; !attached {
		t.Errorf("server container is missing from network: %+v", inspect.Containers)
	}

	if err := cli.Networks().Disconnect(ctx, name, serverID, network.DisconnectOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := cli.Networks().Connect(ctx, name, serverID, network.ConnectOptions{Aliases: []string{"api"}}); err != nil {
		t.Fatal(err)
	}
	alias := "for i in $(seq 20); do wget -qO- http://api:8080/ | grep -q podkit && exit 0; sleep 0.5; done; exit 1"
	if code := run(ctx, t, cli, onNet("sh", "-c", alias)); code != 0 {
		t.Errorf("network alias did not resolve, exit code %d", code)
	}

	if err := cli.Networks().Remove(ctx, name, network.RemoveOptions{}); err == nil {
		t.Fatal("removed a network that is in use")
	}

	rmCtr(t, cli, serverID)
	reports, err := cli.Networks().Prune(ctx, network.PruneOptions{Confirm: true, Filters: label})
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 0 {
		t.Errorf("pruned a network that is in use: %+v", reports)
	}
}
