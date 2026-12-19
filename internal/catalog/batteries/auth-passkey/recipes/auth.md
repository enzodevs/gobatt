# Passkeys

People sign in with a fingerprint, a face or a device PIN. A passkey does not open accounts: keep `auth-code`, `auth-password` or `auth-oidc` beside it, for the first visit and for a lost device.

**Before the first passkey exists, choose the domain.** Passkeys belong to one, and changing it makes all of them useless. The default is the host of `PUBLIC_URL`. To share them between `app.example.com` and `school.example.com`, set this in `configure`:

```go
options.Passkeys = passkey.Config{Name: "Example", Domain: "example.com", Origins: []string{"https://school.example.com"}}
```

Hosts registered while the server runs need no `Origins`: one the product verified (core `verified-host` recipe, `httpx.WithOrigin`) is accepted when it is `Domain` or under it. A customer's own domain (`school.org`) cannot use these passkeys: browsers refuse.

| Operation | Use |
|---|---|
| `POST /api/auth/passkey-login/options`, then `POST /api/auth/passkey-login` `{credential}` | Sign in. No address is asked: the browser lists its passkeys. |
| `POST /api/auth/passkeys/options`, then `POST /api/auth/passkeys` `{name, credential}` | Add one to the signed-in account. |
| `POST /api/auth/prove/passkey/options`, then `POST /api/auth/prove/passkey` `{credential}` | Prove again who is there, or take a second step. |
| `GET /api/auth/passkeys`, `DELETE /api/auth/passkeys/{passkey}` | List and remove. |

The `web` battery has both browser steps in `web/src/lib/passkey.ts`. Elsewhere: pass `publicKey` to `PublicKeyCredential.parseCreationOptionsFromJSON` or `parseRequestOptionsFromJSON`, call `navigator.credentials.create` or `get`, and post the result's `toJSON()`. Browsers require HTTPS, except on `localhost`, and give no passkeys to an IP address: with `PUBLIC_URL=http://127.0.0.1:...` these operations answer 503 `auth.passkey_unavailable`. Use `localhost`, in the browser too.

- 401 `auth.passkey_refused`: offer the other way in. 403 `auth.passkey_unverified_email`: an address must be confirmed first, or a stranger who registered it would keep a key to it. An account without an address may add one.
- A challenge lasts five minutes and works once, in the browser session that asked for it.
- A password reset removes the account's passkeys too: whoever got in with the old password may have added one. Say so on the reset page. Show the list in the account page, so that people can remove one they do not know.
- Adding and removing need a recent proof: 403 `auth.proof_required` means ask for a method of `GET /api/auth/methods`. The last way to sign in cannot be removed (409 `auth.last_method`).

Run `gobatt check`.
