// Command pods lists the pods and their containers.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"text/tabwriter"
	"time"

	"github.com/codifystudios/podkit"
	"github.com/codifystudios/podkit/api/types/pod"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cli, err := podkit.New(podkit.FromEnv, podkit.WithAPIVersionNegotiation())
	if err != nil {
		return err
	}
	defer cli.Close()

	list, err := cli.PodList(ctx, pod.ListOptions{})
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "POD\tSTATUS\tCONTAINER\tSTATE")
	for _, p := range list {
		for _, c := range p.Containers {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", p.Name, p.Status, c.Name, c.Status)
		}
	}
	return w.Flush()
}
