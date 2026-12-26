//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/secret"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/pkg/stdcopy"
)

func newSecret(ctx context.Context, t *testing.T, cli *client.Client, name, value string, opts secret.CreateOptions) string {
	t.Helper()

	id, err := cli.Secrets().Create(ctx, name, []byte(value), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ok, err := cli.Secrets().Exists(context.Background(), name)
		if err == nil && ok {
			err = cli.Secrets().Remove(context.Background(), name)
		}
		if err != nil {
			t.Errorf("remove secret %s: %v", name, err)
		}
	})
	return id
}

func output(ctx context.Context, t *testing.T, cli *client.Client, spec container.CreateSpec) string {
	t.Helper()

	id := newCtr(ctx, t, cli, spec)
	if err := cli.Containers().Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Containers().Wait(ctx, id, container.WaitOptions{
		Conditions: []container.WaitCondition{container.WaitConditionExited},
	}); err != nil {
		t.Fatal(err)
	}
	logs, err := cli.Containers().Logs(ctx, id, container.LogsOptions{Stdout: true, Stderr: true})
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	var out bytes.Buffer
	if _, err := stdcopy.StdCopy(&out, &out, logs); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestSecrets(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)
	name := randName(t)

	id := newSecret(ctx, t, cli, name, "first", secret.CreateOptions{Labels: map[string]string{"io.podkit.test": name}})

	f := filters.New()
	f.Add("name", name)
	list, err := cli.Secrets().List(ctx, secret.ListOptions{Filters: f})
	if err != nil || len(list) != 1 || list[0].ID != id || list[0].Spec.Labels["io.podkit.test"] != name || list[0].CreatedAt.IsZero() {
		t.Errorf("list = %+v, error = %v", list, err)
	}
	if d, err := cli.Secrets().Inspect(ctx, name, secret.InspectOptions{}); err != nil || d.ID != id || d.Value != "" {
		t.Errorf("inspect id = %q, error = %v", d.ID, err)
	}
	if d, err := cli.Secrets().Inspect(ctx, name, secret.InspectOptions{ShowValue: true}); err != nil || d.Value != "first" {
		t.Errorf("unexpected value, error = %v", err)
	}

	if _, err := cli.Secrets().Create(ctx, name, []byte("x"), secret.CreateOptions{}); err == nil {
		t.Error("duplicate create succeeded")
	}
	if _, err := cli.Secrets().Create(ctx, name, []byte("x"), secret.CreateOptions{Ignore: true}); err != nil {
		t.Errorf("ignore: %v", err)
	}
	newSecret(ctx, t, cli, name, "second\n", secret.CreateOptions{Replace: true})

	got := output(ctx, t, cli, container.CreateSpec{
		SecretEnv: map[string]string{"FROM_SECRET": name},
		Secrets:   []container.Secret{{Source: name, Target: "mounted", Mode: 0o400}},
		Command:   []string{"sh", "-c", `printf %s "$FROM_SECRET"; cat /run/secrets/mounted; stat -c %a /run/secrets/mounted`},
	})
	if got != "second\nsecond\n400\n" {
		t.Errorf("container output = %q", got)
	}
	if mode := output(ctx, t, cli, container.CreateSpec{
		Secrets: []container.Secret{{Source: name}},
		Command: []string{"sh", "-c", "stat -c %a /run/secrets/" + name},
	}); mode != "444\n" {
		t.Errorf("default mode = %q", mode)
	}

	if err := cli.Secrets().Remove(ctx, name); err != nil {
		t.Fatal(err)
	}
	if ok, err := cli.Secrets().Exists(ctx, name); err != nil || ok {
		t.Errorf("exists = %v, error = %v", ok, err)
	}
}
