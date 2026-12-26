//go:build integration

package integration_test

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/kube"
	"github.com/codifystudios/podkit/api/types/network"
)

func manifestYAML(name string) string {
	return strings.NewReplacer("NAME", name, "IMAGE", busybox, "VALUE", base64.StdEncoding.EncodeToString([]byte("hidden"))).Replace(`apiVersion: v1
kind: Secret
metadata:
  name: NAME-secret
data:
  value: VALUE
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: NAME-data
spec:
  accessModes: [ReadWriteOnce]
  resources:
    requests:
      storage: 1Mi
---
apiVersion: v1
kind: Pod
metadata:
  name: NAME
spec:
  containers:
    - name: app
      image: IMAGE
      command: ["sleep", "300"]
      env:
        - name: VALUE
          valueFrom:
            secretKeyRef:
              name: NAME-secret
              key: value
      volumeMounts:
        - name: data
          mountPath: /data
  volumes:
    - name: data
      persistentVolumeClaim:
        claimName: NAME-data
`)
}

func TestKube(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)
	name := randName(t)
	yaml := manifestYAML(name)

	if _, err := cli.Networks().Create(ctx, network.CreateOptions{Name: name}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cli.Networks().Remove(context.Background(), name, network.RemoveOptions{}); err != nil {
			t.Errorf("remove network: %v", err)
		}
	})
	t.Cleanup(func() {
		if ok, _ := cli.Pods().Exists(context.Background(), name); ok {
			if _, err := cli.Kube().Down(context.Background(), strings.NewReader(yaml), kube.DownOptions{Force: true}); err != nil {
				t.Errorf("down: %v", err)
			}
		}
	})

	options := kube.PlayOptions{Networks: []string{name}, Labels: map[string]string{"io.podkit.test": name}}
	played, err := cli.Kube().Play(ctx, strings.NewReader(yaml), options)
	if err != nil {
		t.Fatal(err)
	}
	if len(played.Pods) != 1 || len(played.Pods[0].Containers) != 1 || len(played.Volumes) != 1 || len(played.Secrets) != 1 {
		t.Errorf("played = %+v", played)
	}

	generated, err := cli.Generate().Kube(ctx, []string{name}, kube.GenerateOptions{Service: true})
	if err != nil || !strings.Contains(generated, "kind: Pod") || !strings.Contains(generated, "kind: Service") && !strings.Contains(generated, "name: "+name) {
		t.Errorf("generated = %q, error = %v", generated, err)
	}

	units, err := cli.Generate().Systemd(ctx, name, kube.SystemdOptions{UseName: true})
	if err != nil || !strings.Contains(units["pod-"+name], "[Service]") || len(units) < 2 {
		t.Errorf("units = %v, error = %v", units, err)
	}
	_, err = cli.Generate().Systemd(ctx, name, kube.SystemdOptions{New: true})
	t.Logf("new units for an API pod: %v", err)

	down, err := cli.Kube().Down(ctx, strings.NewReader(yaml), kube.DownOptions{Force: true})
	if err != nil || len(down.RemovedPods) != 1 || len(down.RemovedVolumes) != 1 || len(down.RemovedSecrets) != 1 {
		t.Errorf("down = %+v, error = %v", down, err)
	}

	var archive bytes.Buffer
	tw := tar.NewWriter(&archive)
	if err := tw.WriteHeader(&tar.Header{Name: "play.yaml", Mode: 0o600, Size: int64(len(yaml))}); err != nil {
		t.Fatal(err)
	}
	tw.Write([]byte(yaml))
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	options.Start = &stopped
	if played, err = cli.Kube().PlayArchive(ctx, &archive, options); err != nil || len(played.Pods) != 1 {
		t.Fatalf("played archive = %+v, error = %v", played, err)
	}
	info, err := cli.Containers().Inspect(ctx, played.Pods[0].Containers[0], container.InspectOptions{})
	if err != nil || info.State.Status == string(container.WaitConditionRunning) {
		t.Errorf("container was started, error = %v", err)
	}
	if _, err := cli.Kube().Down(ctx, strings.NewReader(yaml), kube.DownOptions{Force: true}); err != nil {
		t.Error(err)
	}
}
