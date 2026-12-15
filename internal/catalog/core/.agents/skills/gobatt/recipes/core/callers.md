# Serve callers that are not users

A turnstile, a sensor, a shared tablet, a customer's server or directory (SCIM) is not a person: do not create a user for it. Give it a row of its own, with a workspace, a token digest and a status.

```go
type callerKey struct{}

// In configure. The token is "dev_" + rand.Text(); only its digest is stored.
o.Bearer = func(ctx context.Context, token string) (context.Context, string, error) {
	digest := sha256.Sum256([]byte(token))
	d, err := shop.Queries().ActiveDevice(ctx, digest[:])
	if err != nil {
		return nil, "", err // 401
	}
	return context.WithValue(ctx, callerKey{}, d), "device:" + d.ID.String(), nil
}

// DeviceOnly marks the operations devices call.
type DeviceOnly struct{}

func (DeviceOnly) Authorize(ctx context.Context, _ auth.Session) error {
	if _, ok := ctx.Value(callerKey{}).(sqlc.Device); !ok {
		return huma.Error401Unauthorized("device token required")
	}
	return nil
}
```

`Bearer` gets every `Authorization: Bearer` token that does not begin with `tok_`, which are users' API tokens. Such a caller is refused by `auth.SignedIn`, `tenancy.Scope` and everything that needs a user, even when the request also carries a cookie. Take the workspace from the caller's row, never from the request.

**People at a shared device** (badge and PIN): the device authenticates as above; the person is a row of your product. Put a short random shift token, returned after the PIN, in a header of your own, store its digest with the device and the person, and check both on each call. Limit PIN guesses per person and per device.

**Requests.** Each caller may send 5 a second and 30 at once. A busy device needs `options.RequestLimit`, which applies to everyone, or `r.Auth.Unlimited("POST /api/scans/{gate}")` with a limit of its own.

**Another site posts here** (a SAML identity provider, a payment page): `r.Auth.CrossSite("POST /api/saml/{customer}")` in `options.Start`. The request arrives without cookies. Verify the signature in its body before anything else.

## Verification

Through `accounts.Handler`: an unknown, revoked or other workspace's token answers 401 or 404; a device cannot call `/api/auth/me` or a user's operation, with a cookie or without; a user cannot call a device's.
