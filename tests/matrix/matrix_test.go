//go:build matrix

// Package matrix runs the integration tests against several Podman versions,
// rootful and rootless, each in a privileged container of quay.io/podman/stable.
//
// PODKIT_PODMAN is the command that runs the containers, "podman" or
// "sudo podman". PODKIT_VERSIONS overrides the image tags. If PODKIT_COVERDIR
// names a directory, the coverage profiles of the runs are written there.
package matrix_test

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	// The long-term support release and the current one.
	versions = "v5.8 v5.8-rootless v6.2 v6.2-rootless"
	busybox  = "docker.io/library/busybox:1.37"
	registry = "docker.io/library/registry:2"

	// Netavark of Podman 5.8 now and then fails to delete its own chain and
	// keeps failing until the host is replaced.
	broken = `nftables error: "nft" did not return successfully`
)

func podman(args ...string) *exec.Cmd {
	command := strings.Fields(cmp.Or(os.Getenv("PODKIT_PODMAN"), "podman"))
	return exec.Command(command[0], append(command[1:], args...)...)
}

func run(t *testing.T, args ...string) {
	t.Helper()

	if out, err := podman(args...).CombinedOutput(); err != nil {
		t.Fatalf("podman %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// prepare builds the test binaries and saves the images the tests use.
func prepare(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Compose is a module of its own.
	for file, source := range map[string]struct{ module, pkg string }{
		"it.test":      {"..", "./integration"},
		"compose.test": {"../../compose", "./tests"},
	} {
		args := []string{"test", "-c", "-tags", "integration", "-o", filepath.Join(dir, file)}
		if os.Getenv("PODKIT_COVERDIR") != "" {
			args = append(args, "-cover", "-coverpkg=github.com/codifystudios/podkit/...")
		}
		build := exec.Command("go", append(args, source.pkg)...)
		build.Dir = source.module
		build.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v\n%s", file, err, out)
		}
	}

	conf, err := os.ReadFile("containers.conf")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "containers.conf"), conf, 0o644); err != nil {
		t.Fatal(err)
	}

	for file, image := range map[string]string{"busybox.tar": busybox, "registry.tar": registry} {
		if podman("image", "exists", image).Run() != nil {
			run(t, "pull", "-q", image)
		}
		run(t, "save", "-q", "-o", filepath.Join(dir, file), image)
	}
	return dir
}

func TestMatrix(t *testing.T) {
	dir := prepare(t)

	for _, version := range strings.Fields(cmp.Or(os.Getenv("PODKIT_VERSIONS"), versions)) {
		t.Run(version, func(t *testing.T) {
			if test(t, dir, version, true) {
				t.Log("netavark broke, starting over in a new container")
				test(t, dir, version, false)
			}
		})
	}
}

// test runs the suites once. With retry it reports a broken firewall to the
// caller instead of failing.
func test(t *testing.T, dir, target string, retry bool) (again bool) {
	name := "podkit-matrix-" + target
	version, rootless := strings.CutSuffix(target, "-rootless")
	run(t, "run", "-d", "--rm", "--privileged", "--systemd=always", "--name", name,
		"-v", dir+":/p:ro", "quay.io/podman/stable:"+version, "/usr/sbin/init")
	defer run(t, "rm", "-f", "-v", "-t", "5", name)

	booted := func() bool {
		out, _ := podman("exec", name, "systemctl", "is-system-running").Output()
		state := strings.TrimSpace(string(out))
		return state == "running" || state == "degraded"
	}
	wait(t, "systemd", booted)

	run(t, "exec", name, "mount", "--make-rshared", "/")
	env := []string{"-e", "CONTAINERS_CONF_OVERRIDE=/p/containers.conf", "-e", "XDG_RUNTIME_DIR=/run"}
	if rootless {
		// The image comes with the user "podman", which gets its own systemd.
		run(t, "exec", name, "loginctl", "enable-linger", "podman")
		wait(t, "the user session", func() bool {
			return podman("exec", name, "test", "-S", "/run/user/1000/bus").Run() == nil
		})
		env = []string{
			"-u", "podman", "-e", "HOME=/home/podman", "-e", "XDG_RUNTIME_DIR=/run/user/1000",
			"-e", "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus",
			"-e", "CONTAINERS_CONF_OVERRIDE=/p/containers.conf",
		}
	}
	inside := func(extra []string, command ...string) []string {
		args := append([]string{"exec"}, env...)
		args = append(args, extra...)
		return append(append(args, name), command...)
	}
	run(t, inside(nil, "podman", "load", "-q", "-i", "/p/busybox.tar")...)
	run(t, inside(nil, "podman", "load", "-q", "-i", "/p/registry.tar")...)
	run(t, inside([]string{"-d"}, "podman", "system", "service", "--time=0", "unix:///tmp/podman.sock")...)
	wait(t, "the service", func() bool {
		return podman("exec", name, "test", "-S", "/tmp/podman.sock").Run() == nil
	})

	runs := 0
	suite := func(binary string, env []string, flags ...string) {
		args := append([]string{"-e", "CONTAINER_HOST=unix:///tmp/podman.sock"}, env...)
		command := append([]string{"/p/" + binary, "-test.v", "-test.timeout=5m"}, flags...)
		coverage := os.Getenv("PODKIT_COVERDIR")
		profile := fmt.Sprintf("coverage-%s-%s-%d.out", target, binary, runs)
		runs++
		if coverage != "" {
			command = append(command, "-test.coverprofile=/tmp/"+profile)
			defer func() {
				// A copy through the pipe belongs to the caller, also with sudo.
				data, err := podman("exec", name, "cat", "/tmp/"+profile).Output()
				if err == nil {
					err = os.WriteFile(filepath.Join(coverage, profile), data, 0o644)
				}
				if err != nil {
					t.Errorf("coverage of %s: %v", binary, err)
				}
			}()
		}
		out, err := podman(inside(args, command...)...).CombinedOutput()
		if err != nil {
			if retry && strings.Contains(string(out), broken) {
				t.Logf("%s:\n%s", binary, out)
				again = true
				return
			}
			t.Errorf("tests failed: %v\n%s", err, out)
			return
		}
		for line := range strings.Lines(string(out)) {
			if strings.Contains(line, "is not available locally") {
				t.Errorf("image missing: %s", strings.TrimSpace(line))
			} else if strings.HasPrefix(line, "--- ") || strings.Contains(line, "_test.go:") {
				t.Log(strings.TrimSpace(line))
			}
		}
	}

	// Checkpointing freezes the outer container together with the inner one.
	// The later suites are skipped once the run has to be repeated.
	suite("it.test", []string{"-e", "PODKIT_IT_PRUNE=1"}, "-test.skip=TestCheckpointRestore")
	// The document it checks is not part of the binary.
	if !again {
		suite("compose.test", nil, "-test.skip=TestSupportDocument")
	}
	// These remove images and pods, so they run after everything else.
	if !again {
		suite("it.test", []string{"-e", "PODKIT_IT_ISOLATED=1"},
			"-test.run=TestImagePrune|TestRemoveAllArtifactsAndQuadlets|TestImageAndPodRemoveAll")
	}
	return again
}

func wait(t *testing.T, what string, ready func() bool) {
	t.Helper()

	for range 200 {
		if ready() {
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
	t.Fatalf("%s did not come up", what)
}
