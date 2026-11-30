# Exercise a property and assess its tests

Choose a domain invariant with a deterministic oracle. Generate boundary-biased inputs using rapid and preserve a minimized failing case as a regression fixture. Run mutation analysis against the affected package and review surviving mutations.

## Lockset dependencies

```sh
go get pgregory.net/rapid@v1.3.0
go get github.com/go-gremlins/gremlins@v0.6.0
```

## Verification

Introduce a deliberate boundary error, confirm the property fails, then restore the implementation. Run `gobatt check`.
