package client_test

import (
	"testing"

	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/internal/socket"
)

func TestNew(t *testing.T) {
	cli, err := client.New()
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got, want := cli.Host(), socket.Discover(); got != want {
		t.Errorf("Host() = %q, want %q", got, want)
	}

	if got := cli.ClientVersion(); got != client.DefaultAPIVersion {
		t.Errorf("ClientVersion() = %q, want %q", got, client.DefaultAPIVersion)
	}
}

func TestNewInvalidHost(t *testing.T) {
	_, err := client.New(client.WithHost("invalid://localhost"))
	if err == nil {
		t.Fatal("expected an error for unsupported scheme")
	}
}

func TestNewExplicitHost(t *testing.T) {
	const host = "unix:///tmp/custom-podman.sock"

	cli, err := client.New(client.WithHost(host))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.Host(); got != host {
		t.Errorf("Host() = %q, want %q", got, host)
	}
}

func TestClose(t *testing.T) {
	cli, err := client.New()
	if err != nil {
		t.Fatal(err)
	}

	if err := cli.Close(); err != nil {
		t.Fatal(err)
	}

	if err := cli.Close(); err != nil {
		t.Fatal(err)
	}
}
