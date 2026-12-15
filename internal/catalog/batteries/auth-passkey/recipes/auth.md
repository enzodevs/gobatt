# Passkeys

People sign in with a fingerprint, a face or a device PIN. A passkey does not open accounts: keep `auth-code`, `auth-password` or `auth-oidc` beside it, for the first visit and for a lost device.

**Before the first passkey exists, choose the domain.** Passkeys belong to one, and changing it makes all of them useless. The default is the host of `PUBLIC_URL`. To share them between `app.example.com` and `school.example.com`, set this in `configure`:

```go
options.Passkeys = passkey.Config{Name: "Example", Domain: "example.com", Origins: []string{"https://school.example.com"}}
```

| Operation | Use |
|---|---|
| `POST /api/auth/passkey-login/options`, then `POST /api/auth/passkey-login` `{credential}` | Sign in. No address is asked: the browser lists its passkeys. |
| `POST /api/auth/passkeys/options`, then `POST /api/auth/passkeys` `{name, credential}` | Add one to the signed-in account. |
| `GET /api/auth/passkeys`, `DELETE /api/auth/passkeys/{passkey}` | List and remove. |

The `web` battery has both browser steps in `web/src/lib/passkey.ts`. Elsewhere: pass `publicKey` to `PublicKeyCredential.parseCreationOptionsFromJSON` or `parseRequestOptionsFromJSON`, call `navigator.credentials.create` or `get`, and post the result's `toJSON()`. Browsers require HTTPS, except on `localhost`, and give no passkeys to an IP address: with `PUBLIC_URL=http://127.0.0.1:...` these operations answer 503 `auth.passkey_unavailable`. Use `localhost`, in the browser too.

- 401 `auth.passkey_refused`: offer the other way in. 403 `auth.passkey_unverified_email`: the address must be confirmed first, or a stranger who registered it would keep a key to it.
- A challenge lasts five minutes and works once, in the browser session that asked for it.
- A password reset removes the account's passkeys too: whoever got in with the old password may have added one. Say so on the reset page. Show the list in the account page, so that people can remove one they do not know.
- For a product where adding a passkey needs more than an open session, check that in the product before showing the button, and put the rule in `internal/passkey`'s `owner`.

Run `gobatt check`.
