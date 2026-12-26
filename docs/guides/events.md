# Events

```go
args := filters.New()
args.Add("type", "container")

feed, err := cli.Events(ctx, events.Options{Filters: args})
if err != nil {
	return err
}
defer feed.Close()

for {
	event, err := feed.Next()
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Println(event.Action, event.Actor.Attributes["name"])
}
```

The stream stays open until the context is canceled. `Since` and `Until` read
past events, and `NoStream` ends after them.
