# HTTP defaults, and how to change one

`accounts.Handler` wraps every route, battery and product alike. Test through it, not the bare mux.

**Content-Security-Policy.** Pages may load only from this origin (inline styles, `data:` and `blob:` images allowed); API answers may load nothing. A page that needs another origin (Stripe.js, presigned uploads, remote images) replaces the header in middleware; keep the list short and never add `'unsafe-inline'` or `*` to `script-src`:

```go
o.Middleware = func(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if !strings.HasPrefix(r.URL.Path, "/api/") {
            w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'; img-src 'self' data: blob:; object-src 'none'; style-src 'self' 'unsafe-inline'; script-src 'self' https://js.stripe.com; frame-src https://js.stripe.com; connect-src 'self' https://api.stripe.com")
        }
        next.ServeHTTP(w, r)
    })
}
```

**Slow clients.** A client has 30 seconds to take each 64 KB of a response, so streams and large downloads last as long as they keep moving and a stalled client is dropped. Do not set `http.Server.WriteTimeout`: it would cut them off. A route that needs another limit calls `http.NewResponseController(w).SetWriteDeadline(t)`; from then on that deadline is its own to renew.

**Text.** The route helpers refuse NUL and invalid UTF-8 in any input with 422 `invalid_text`, because Postgres cannot store them. `[]byte` inputs pass unchecked. A raw handler that stores text checks for itself.

## Verification

Assert the header through `accounts.Handler`, then load the page and read the browser console for policy violations.
