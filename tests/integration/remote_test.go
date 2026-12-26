//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/events"
	types "github.com/codifystudios/podkit/api/types/exec"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/pkg/stdcopy"
)

func freePort(t *testing.T) int {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// daemon runs a server until the test ends.
func daemon(t *testing.T, port int, name string, args ...string) {
	t.Helper()

	var log bytes.Buffer
	cmd := exec.Command(name, args...)
	// With CONTAINER_HOST, even empty, the podman CLI has no service command.
	cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, "CONTAINER_HOST=") })
	cmd.Stdout, cmd.Stderr = &log, &log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if t.Failed() {
			t.Log(log.String())
		}
	})

	for range 100 {
		c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			c.Close()
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("%s did not listen", name)
}

// checkRemote runs a request, a half-closed exec session and a canceled stream.
func checkRemote(t *testing.T, cli *client.Client) {
	t.Helper()

	ctx, local := newClient(t)
	needBusybox(ctx, t, local)
	id := startSleeper(ctx, t, local, container.CreateSpec{})

	if _, err := cli.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Containers().Inspect(ctx, id, container.InspectOptions{}); err != nil {
		t.Fatal(err)
	}

	session, err := cli.Exec().Create(ctx, id, types.CreateOptions{
		Cmd:         []string{"cat"},
		AttachStdin: true, AttachStdout: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := cli.Exec().Attach(ctx, session, types.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	input := strings.Repeat("podkit\n", 100_000)
	sent := make(chan error, 1)
	go func() {
		_, err := io.WriteString(conn, input)
		sent <- errors.Join(err, conn.CloseWrite())
	}()

	var out bytes.Buffer
	if _, err := stdcopy.StdCopy(&out, io.Discard, conn); err != nil {
		t.Fatal(err)
	}
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	if out.String() != input {
		t.Errorf("got %d bytes, want %d", out.Len(), len(input))
	}

	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, err := cli.System().Events(streamCtx, events.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	time.AfterFunc(500*time.Millisecond, cancel)
	for {
		if _, err := stream.Next(); err != nil {
			break
		}
	}
	if ctx.Err() != nil {
		t.Error("stream was not canceled")
	}
}

func keygen(t *testing.T, path string) string {
	t.Helper()

	out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", path).CombinedOutput()
	if err != nil {
		t.Fatalf("ssh-keygen: %v: %s", err, out)
	}
	public, err := os.ReadFile(path + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	return string(public)
}

func write(t *testing.T, path string, data []byte) string {
	t.Helper()

	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSSH(t *testing.T) {
	sshd, err := exec.LookPath("sshd")
	if err != nil {
		t.Skip("sshd is not installed")
	}
	_, local := newClient(t)
	socket, ok := strings.CutPrefix(local.Host(), "unix://")
	if !ok {
		t.Fatalf("unexpected host %q", local.Host())
	}

	dir := t.TempDir()
	hostKey := keygen(t, filepath.Join(dir, "host"))
	identity := filepath.Join(dir, "id")
	authorized := write(t, filepath.Join(dir, "authorized"), []byte(keygen(t, identity)))
	port := freePort(t)
	config := write(t, filepath.Join(dir, "sshd_config"), fmt.Appendf(nil,
		"ListenAddress 127.0.0.1:%d\nHostKey %s\nAuthorizedKeysFile %s\nPidFile none\n"+
			"StrictModes no\nPasswordAuthentication no\nKbdInteractiveAuthentication no\n",
		port, filepath.Join(dir, "host"), authorized))
	daemon(t, port, sshd, "-D", "-e", "-f", config)

	entry := func(key string) []byte { return fmt.Appendf(nil, "[127.0.0.1]:%d %s", port, key) }
	dial := func(t *testing.T, path, knownHosts string) *client.Client {
		t.Helper()

		cli, err := client.New(
			client.WithHost(fmt.Sprintf("ssh://127.0.0.1:%d%s", port, path)),
			client.WithSSHIdentity(identity),
			client.WithSSHKnownHosts(knownHosts),
			client.WithAPIVersionNegotiation(),
		)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cli.Close() })
		return cli
	}
	known := write(t, filepath.Join(dir, "known_hosts"), entry(hostKey))

	t.Run("socket", func(t *testing.T) { checkRemote(t, dial(t, socket, known)) })
	t.Run("default socket", func(t *testing.T) {
		if _, err := dial(t, "", known).System().Info(t.Context()); err != nil {
			t.Fatal(err)
		}
	})

	other := keygen(t, filepath.Join(dir, "other"))
	for name, content := range map[string][]byte{"unknown": nil, "changed": entry(other)} {
		t.Run(name+" host key", func(t *testing.T) {
			path := write(t, filepath.Join(dir, name), content)
			_, err := dial(t, socket, path).Ping(t.Context())
			if err == nil || !strings.Contains(err.Error(), "Host key verification failed") {
				t.Errorf("error = %v", err)
			}
		})
	}
}

type authority struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
	file string
}

// issue writes a certificate and key signed by parent, or a CA without one.
func issue(t *testing.T, dir, name string, parent *authority) (string, string, *authority) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	signer, signerKey := cert, key
	if parent == nil {
		cert.IsCA, cert.BasicConstraintsValid = true, true
		cert.KeyUsage = x509.KeyUsageCertSign
		cert.ExtKeyUsage = nil
	} else {
		signer, signerKey = parent.cert, parent.key
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, signer, &key.PublicKey, signerKey)
	if err != nil {
		t.Fatal(err)
	}
	private, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certFile := write(t, filepath.Join(dir, name+".pem"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	keyFile := write(t, filepath.Join(dir, name+".key"), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: private}))
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile, &authority{cert: parsed, key: key, file: certFile}
}

func TestTLS(t *testing.T) {
	dir := t.TempDir()
	_, _, ca := issue(t, dir, "ca", nil)
	_, _, stranger := issue(t, dir, "stranger", nil)
	serverCert, serverKey, _ := issue(t, dir, "server", ca)
	clientCert, clientKey, _ := issue(t, dir, "client", ca)

	port := freePort(t)
	address := fmt.Sprintf("127.0.0.1:%d", port)
	daemon(t, port, "podman", "system", "service", "--time=0",
		"--tls-cert="+serverCert, "--tls-key="+serverKey, "--tls-client-ca="+ca.file,
		"tcp://"+address)

	dial := func(t *testing.T, caFile, cert, key string) *client.Client {
		t.Helper()

		cli, err := client.New(
			client.WithHost("tcp://"+address),
			client.WithTLSFiles(caFile, cert, key),
			client.WithAPIVersionNegotiation(),
		)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cli.Close() })
		return cli
	}

	t.Run("mutual", func(t *testing.T) { checkRemote(t, dial(t, ca.file, clientCert, clientKey)) })
	t.Run("wrong CA", func(t *testing.T) {
		if _, err := dial(t, stranger.file, clientCert, clientKey).Ping(t.Context()); err == nil {
			t.Error("unknown CA accepted")
		}
	})
	t.Run("no client certificate", func(t *testing.T) {
		if _, err := dial(t, ca.file, "", "").Ping(t.Context()); err == nil {
			t.Error("request without certificate accepted")
		}
	})
}
