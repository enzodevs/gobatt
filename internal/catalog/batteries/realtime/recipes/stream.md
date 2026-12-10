# Push changes to open pages

In the transaction that changes the data, call `realtime.Notify(ctx, tx, "event:"+id)`. When it commits, every instance wakes its own subscribers of that topic. The signal carries no data: each stream reads the state again, under its own authorization. Notify only when a reader would see a difference, because Postgres serializes the commits that notify.

Register the stream like any route, so its input declares who may call it (`huma/sse` would skip that decision). This is the whole stream:

```go
type streamIn struct {
	auth.SignedIn
	Event uuid.UUID `path:"event"`
}

auth.Get(api, r.Auth, "/api/events/{event}/stream", func(ctx context.Context, in *streamIn) (*huma.StreamResponse, error) {
	if err := shop.CanSee(ctx, in.Event); err != nil {
		return nil, err // 403 or 404, before the stream opens
	}
	return &huma.StreamResponse{Body: func(c huma.Context) {
		changes, stop := r.Realtime.Subscribe("event:" + in.Event.String())
		defer stop()
		w, ok := c.BodyWriter().(http.ResponseWriter)
		if !ok {
			return
		}
		c.SetHeader("Content-Type", "text/event-stream")
		c.SetHeader("X-Accel-Buffering", "no")
		out := http.NewResponseController(w)
		refresh := time.NewTicker(20 * time.Second) // keeps proxies from closing it
		defer refresh.Stop()
		end := time.After(10 * time.Minute) // the browser reconnects and is authorized again
		for {
			data, err := shop.Snapshot(ctx, in.Event) // one JSON line, read from r.Pool
			if err != nil || out.SetWriteDeadline(time.Now().Add(10*time.Second)) != nil {
				return
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil || out.Flush() != nil {
				return
			}
			select {
			case _, open := <-changes:
				if !open {
					return // the server is stopping
				}
			case <-refresh.C:
			case <-end:
				return
			case <-ctx.Done():
				return
			}
		}
	}}, nil
})
```

- Subscribe before the first read, as above, or a change in between is lost.
- Read from `r.Pool`. `r.Replica` may not have the change yet.
- The signal wakes every open stream of the topic at once: keep the query cheap, and cache it per topic when thousands watch the same thing.
- The browser side is `new EventSource(url)`; it sends the session cookie and reconnects by itself.
- For messages in both directions use `go get github.com/coder/websocket@v1.8.15`: authenticate the upgrade, check the origin, bound message size and queues.

## Verification

Run two broadcasters on one test database (see `internal/realtime/realtime_test.go`), commit a change and receive it on both streams. Check that a rolled-back change sends nothing, that a caller without access gets no stream, and that shutdown ends open streams. Run `gobatt check`.
