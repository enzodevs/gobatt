# Trial a resumable workflow

Give each business operation a stable workflow ID. Record the workflow input independently of its attempt number. Put external effects in retriable steps with a provider idempotency key. Use a dedicated schema and explicit migrations.

## Lockset dependencies

```sh
go get github.com/dbos-inc/dbos-transact-golang@v1.10.0
```

## Verification

Interrupt the worker after a step commits, restart it, and assert one external effect. Run `gobatt check`.
