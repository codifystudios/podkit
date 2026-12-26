package client_test

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/client"
)

func TestRemoteOptionErrors(t *testing.T) {
	t.Setenv("CONTAINER_SSHKEY", "")
	tlsOpt := client.WithTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12})

	tests := []struct {
		name string
		opts []client.Option
	}{
		{"tls on unix", []client.Option{client.WithHost("unix:///s"), tlsOpt}},
		{"tls on http", []client.Option{client.WithHost("http://h"), tlsOpt}},
		{"tls on ssh", []client.Option{client.WithHost("ssh://h"), tlsOpt}},
		{"ssh option on tcp", []client.Option{client.WithHost("tcp://h:1"), client.WithSSHIdentity("k")}},
		{"ssh with http client", []client.Option{client.WithHost("ssh://h"), client.WithSSHIdentity("k"), client.WithHTTPClient(&http.Client{})}},
		{"tls with http client", []client.Option{client.WithHost("tcp://h:1"), tlsOpt, client.WithHTTPClient(&http.Client{})}},
		{"ssh password", []client.Option{client.WithHost("ssh://u:p@h")}},
		{"user on tcp", []client.Option{client.WithHost("tcp://u@h:1")}},
		{"empty identity", []client.Option{client.WithSSHIdentity("")}},
		{"empty known hosts", []client.Option{client.WithSSHKnownHosts("")}},
		{"nil tls", []client.Option{client.WithTLSConfig(nil)}},
		{"missing CA", []client.Option{client.WithTLSFiles("/nonexistent", "", "")}},
		{"key without cert", []client.Option{client.WithTLSFiles("", "", "key.pem")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := client.New(tt.opts...); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestSSHKeyFromEnvIgnoredElsewhere(t *testing.T) {
	t.Setenv("CONTAINER_HOST", "unix:///run/podman/podman.sock")
	t.Setenv("CONTAINER_SSHKEY", "/k/id")

	if _, err := client.New(client.FromEnv); err != nil {
		t.Fatal(err)
	}
}

func TestTLSFilesUseHTTP1(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Libpod-API-Version", r.Proto)
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()

	ca := filepath.Join(t.TempDir(), "ca.pem")
	cert := &pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}
	if err := os.WriteFile(ca, pem.EncodeToMemory(cert), 0o600); err != nil {
		t.Fatal(err)
	}

	host := strings.Replace(server.URL, "https://", "tcp://", 1)
	cli, err := client.New(client.WithHost(host), client.WithTLSFiles(ca, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	ping, err := cli.Ping(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if ping.LibpodAPIVersion != "HTTP/1.1" {
		t.Errorf("protocol = %s", ping.LibpodAPIVersion)
	}

	untrusted, err := client.New(client.WithHost(server.URL), client.WithTLSConfig(&tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    x509.NewCertPool(),
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer untrusted.Close()

	if _, err := untrusted.Ping(t.Context()); err == nil {
		t.Error("unknown CA accepted")
	}
}
