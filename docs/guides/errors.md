# Errors

A response of the server with an error status is a `*podkit.APIError`:

```go
_, err := cli.ContainerInspect(ctx, "missing", container.InspectOptions{})

var apiErr *podkit.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
	fmt.Println("no such container:", apiErr.Message)
}
```

To ask only whether an object exists, use `ContainerExists`, `ImageExists` and
the other `Exists` methods.

Errors during a pull, push or build arrive on the stream as `*stream.PullError`,
`*stream.PushError` and `*stream.BuildError`. Canceling the context ends every
call with its error.
