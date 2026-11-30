# Trial error reporting

Enable the SDK only with an explicit DSN. Scrub request bodies, cookies, authorization headers and tenant content before sending events. Group by stable exception type and flush on shutdown with a deadline.

## Lockset dependencies

```sh
go get github.com/getsentry/sentry-go@v0.50.0
```

## Verification

Capture a synthetic error with a local transport and inspect the serialized payload for private fields. Run `gobatt check`.
