# HTTP defaults, and how to change one

`accounts.Handler` wraps every route, battery and product alike. Test through it, not the bare mux.

**Content-Security-Policy.** Pages may load only from this origin (inline styles, `data:` and `blob:` images allowed); API answers may load nothing. Change it in one place, `options.ContentPolicy` in `configure`. An empty field keeps its default, and the default has no `script-src`, `frame-src` or `connect-src`, so add those:

```go
o.ContentPolicy.Pages = httpx.PagePolicy + "; script-src 'self' https://js.stripe.com; frame-src https://js.stripe.com; connect-src 'self' https://api.stripe.com"
```

A directive named twice counts once, the first time: to allow remote images, rewrite `img-src` with `strings.Replace`. Keep the list short and never add `'unsafe-inline'` or `*` to `script-src`. For one path only, `options.Middleware` sets the header itself.

**Slow clients.** A client has 30 seconds to take each 64 KB of a response, so streams and large downloads last as long as they keep moving and a stalled client is dropped. Do not set `http.Server.WriteTimeout`: it would cut them off. A route that needs another limit calls `http.NewResponseController(w).SetWriteDeadline(t)`; from then on that deadline is its own to renew.

**Client address.** Each `request` log line names the `client` that rate limits count, so a wrong `TRUSTED_PROXIES` shows there: one private address for every visitor. It is personal data: keep logs only as long as you need them.

**Text.** The route helpers refuse NUL and invalid UTF-8 in any input with 422 `invalid_text`, because Postgres cannot store them. `[]byte` inputs pass unchecked. A raw handler that stores text checks for itself.

## Verification

Assert the header through `accounts.Handler`, then load the page and read the browser console for policy violations.
