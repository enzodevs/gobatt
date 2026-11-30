# Localize a response

Load message bundles at startup. Negotiate an allowed locale using x/text/language and evaluate messages with go-i18n. Keep stable machine-readable error codes and translate the human-facing detail.

## Lockset dependencies

```sh
go get github.com/nicksnyder/go-i18n/v2@v2.7.0
go get golang.org/x/text@v0.44.0
```

## Verification

Test plural forms and fallback for an unsupported locale. Run `gobatt check`.
