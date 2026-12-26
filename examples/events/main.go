// Command events prints what happens in Podman until interrupted.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/codifystudios/podkit"
	"github.com/codifystudios/podkit/api/types/events"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cli, err := podkit.New(podkit.FromEnv, podkit.WithAPIVersionNegotiation())
	if err != nil {
		return err
	}
	defer cli.Close()

	feed, err := cli.Events(ctx, events.Options{})
	if err != nil {
		return err
	}
	defer feed.Close()

	for {
		e, err := feed.Next()
		if errors.Is(err, io.EOF) || ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return err
		}

		at := time.Unix(0, e.TimeNano).Format(time.TimeOnly)
		fmt.Println(at, e.Type, e.Action, e.Actor.Attributes["name"])
	}
}
