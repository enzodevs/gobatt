# Sign in with a mailed code or link

The first sign-in opens the account. One mail carries a six-digit code and a link; either works once, for 10 minutes.

1. `POST /api/auth/code/request` `{email}` answers 200 `{request}` for every address. Keep `request` in memory.
2. `POST /api/auth/code/login` `{request, code}` signs this browser in. Or the link opens `PUBLIC_URL/account/code#<token>`, whose page posts `{token}` to `POST /api/auth/code/link`: that one signs in the browser that opened the link, which may be another device.

With `web` the form is `web/src/pages/code-sign-in.tsx` and the link page is there: see its `sign-in-code.md`. Without it, serve `/account/code` yourself. The page must wait for a press: mail scanners open links, and it works once.

| Answer | Say |
|---|---|
| 401 `auth.invalid_code` | Wrong or expired. Five tries per request, then ask for a new code. |
| 401 `auth.invalid_login_link` | Used or expired: ask again. |
| 429 `auth.code_use_link` | Too many wrong codes for this address today: press the link in the mail. |
| 429 `auth.too_many_codes` | Wait before asking again. |
| 403 `auth.code_registration_closed` | No account, and `options.ClosedRegistration` is on. Asking for a code never says so. |

## Options, in `configure`

- `options.LoginCodeMail` writes the mail. You may leave `m.Code` out, never `m.Link`: after too many wrong codes only the link works. `httpx.Origin(ctx)` names the host in a product with several.

```go
options.LoginCodeMail = func(ctx context.Context, m logincode.Mail) (subject, body string) {
    return "Seu código: " + m.Code, "Digite " + m.Code + " ou abra " + m.Link
}
```

- `options.LoginCodeLimits` sets mails per hour (`PerNetwork`, `Repeats`) and per `Life` (`PerAddress`), wrong codes per address and day (`Wrong`) and `Life`. Each guess has one chance in a million.

## A signed-in person

- **Prove it is you:** `POST /api/auth/prove/code/request`, then `POST /api/auth/prove/code` `{request, code}`. Opens changes that answer 403 `auth.proof_required`.
- **Add or change the address:** `POST /api/auth/email/request` `{email}`, then `POST /api/auth/email` `{request, code}`. It needs a recent proof; 409 `auth.email_taken` comes only after the code.
- `options.CodeNoticeMail` writes these mails: `m.Purpose` is `prove`, `address` or `moved` (no code).

## With other sign-in batteries

- The code reaches the account that owns the address, however it was created. If that address was never proved, its sessions and API tokens end and its password stops working, because a stranger may have registered it. Its owner sets a new password with a reset.
- Whoever reads the account's address can enter it. When an address changes hands, the owner must change it or delete the account.
- Removing `auth-password` keeps its table. Before adding it back, run `UPDATE password_credentials SET pending=true`, or passwords typed by strangers work again. Owners set new ones with a reset.

## With several hosts

The link leads to the verified host it was asked from, and signs in to the whole product, not to one workspace. Whoever controls that host's DNS can read it: pass a customer's own domain to `httpx.WithOrigin` only if you accept that.

## Change the battery

A credential that an unproved account may hold must be dropped in `accounts.OnReclaim`. Never put the code or link in job arguments, logs or the answer to the request. Run `gobatt check`.
