# Evaluate a feature flag

Install a provider when the server starts. Use a stable workspace identifier as evaluation context and define a typed default for each flag. Keep sensitive data out of context and make the fallback safe for an unavailable provider.

## Lockset dependencies

```sh
go get github.com/open-feature/go-sdk@v1.20.0
```

## Verification

Use an in-memory provider to exercise both variants, an absent key, and provider failure. Run `gobatt check`.
