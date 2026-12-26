// Package workflow combines calls of the SDK for common tasks.
package workflow

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/pkg/stdcopy"
)

// EnsureImage pulls an image and waits for the result. Without a policy only a
// missing image is pulled.
func EnsureImage(ctx context.Context, cli *client.Client, reference string, opts image.PullOptions) error {
	if opts.Policy == "" {
		opts.Policy = image.PullPolicyMissing
	}
	stream, err := cli.Images().Pull(ctx, reference, opts)
	if err != nil {
		return err
	}
	defer stream.Close()
	for {
		if _, err := stream.Next(); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
	}
}

// Start provides the image of spec, creates the container and starts it. It
// returns the ID. A container that does not start is removed again.
func Start(ctx context.Context, cli *client.Client, spec container.CreateSpec, pull image.PullOptions) (string, error) {
	id, err := create(ctx, cli, spec, pull)
	if err != nil {
		return "", err
	}
	if err := cli.Containers().Start(ctx, id); err != nil {
		return "", errors.Join(err, remove(ctx, cli, id))
	}
	return id, nil
}

// RunOptions configures Run.
type RunOptions struct {
	Pull image.PullOptions
	// Stdout and Stderr receive the output. Nil discards it. With a terminal
	// everything arrives on Stdout.
	Stdout io.Writer
	Stderr io.Writer
}

// Run runs a container to its end, removes it and returns the exit code. A
// code other than zero is not an error.
func Run(ctx context.Context, cli *client.Client, spec container.CreateSpec, opts RunOptions) (code int, err error) {
	id, err := create(ctx, cli, spec, opts.Pull)
	if err != nil {
		return -1, err
	}
	defer func() {
		err = errors.Join(err, remove(ctx, cli, id))
	}()

	// Attaching before the start loses no output.
	conn, err := cli.Containers().Attach(ctx, id, container.AttachOptions{Stdout: true, Stderr: true})
	if err != nil {
		return -1, err
	}
	defer conn.Close()
	if err := cli.Containers().Start(ctx, id); err != nil {
		return -1, err
	}

	stdout, stderr := opts.Stdout, opts.Stderr
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	if spec.Terminal != nil && *spec.Terminal {
		_, err = io.Copy(stdout, conn)
	} else {
		_, err = stdcopy.StdCopy(stdout, stderr, conn)
	}
	if err != nil {
		return -1, fmt.Errorf("read output: %w", err)
	}

	status, err := cli.Containers().Wait(ctx, id, container.WaitOptions{
		Conditions: []container.WaitCondition{container.WaitConditionExited, container.WaitConditionStopped},
	})
	return int(status), err
}

func create(ctx context.Context, cli *client.Client, spec container.CreateSpec, pull image.PullOptions) (string, error) {
	if spec.Image != "" {
		if err := EnsureImage(ctx, cli, spec.Image, pull); err != nil {
			return "", fmt.Errorf("image %s: %w", spec.Image, err)
		}
	}
	created, err := cli.Containers().Create(ctx, spec)
	return created.ID, err
}

// remove also works if ctx was canceled.
func remove(ctx context.Context, cli *client.Client, id string) error {
	_, err := cli.Containers().Remove(context.WithoutCancel(ctx), id,
		container.RemoveOptions{Force: true, Volumes: true})
	return err
}
