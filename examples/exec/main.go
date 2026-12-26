// Command exec runs a command in a running container and exits with its code.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/codifystudios/podkit"
	"github.com/codifystudios/podkit/api/types/exec"
	"github.com/codifystudios/podkit/pkg/stdcopy"
)

func main() {
	code, err := run()
	if err != nil {
		log.Fatal(err)
	}
	os.Exit(code)
}

func run() (int, error) {
	if len(os.Args) < 3 {
		return 0, fmt.Errorf("usage: exec <container> <command> [args...]")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cli, err := podkit.New(podkit.FromEnv, podkit.WithAPIVersionNegotiation())
	if err != nil {
		return 0, err
	}
	defer cli.Close()

	id, err := cli.ExecCreate(ctx, os.Args[1], exec.CreateOptions{
		Cmd:          os.Args[2:],
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		return 0, err
	}

	conn, err := cli.ExecAttach(ctx, id, exec.StartOptions{})
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	if _, err := stdcopy.StdCopy(os.Stdout, os.Stderr, conn); err != nil {
		return 0, err
	}

	session, err := cli.ExecInspect(ctx, id)
	if err != nil {
		return 0, err
	}
	return session.ExitCode, nil
}
