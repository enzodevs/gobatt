# Stream workspace events

Use text/event-stream for server-only updates. Give events stable IDs and define reconnect behavior for Last-Event-ID. For duplex messages use coder/websocket, authenticate the upgrade, enforce origin policy, and bound queues and message sizes.

## Lockset dependencies

```sh
go get github.com/coder/websocket@v1.8.15
```

## Verification

Disconnect a slow client during publication and verify cancellation plus scoped replay. Run `gobatt check`.
