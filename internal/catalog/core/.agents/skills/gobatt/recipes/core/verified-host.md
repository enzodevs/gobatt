# Select a workspace by verified host

Provision a product domains table with a unique canonical hostname, workspace FK and active/verified state. Verify domain control before activation; deactivate on loss or reassignment. Look up exact active mappings to active workspaces. Don't infer a workspace from a suffix or treat www as an alias unless registered separately.

Use the same normalizer for registration and requests: accept DNS hostnames in ASCII (pre-register IDNs as A-labels), lowercase, strip a valid optional port and one terminal dot, reject invalid labels, lists, empty hosts and malformed ports. Use the request Host. Accept a forwarded host only from a configured ingress verified by the immediate connection, which strips client-supplied forwarding headers and sets one authoritative value. Reject ambiguous input.

Resolve once into request context. Before login, expose only a dedicated public projection (e.g. display name and public logo); no membership list, settings or private assets. Fail closed on unknown/inactive domains. For private routes, use `tenancy.Scope.Select` to return the registered workspace; if requested path UUID is nonzero and disagrees, return 404, even for a dual member. Call Scope.Member afterward through the normal route flow: selection is not authorization. Scope every resource query. Never route payment webhooks by browser host.

Wire the mux in `configure`, not Huma middleware in `Routes`. `lookupVerified` is product-owned: normalize and query using `r.Queries` saved in `registerApp`, before serving. Return uuid.Nil on refusal; public tenant handlers must refuse that value too. `httpx.WithOrigin` makes account and invitation links use that host instead of `PUBLIC_URL`: pass the registered name (with the port in local development, `http://` there), never `r.Host` unchecked.

```go
type hostKey struct{} // product-private context key

func configure(o *appOptions) error {
    o.HideWorkspaceRoutes = true
    o.Middleware = func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            id, host := lookupVerified(r.Context(), r.Host) // host: the registered name, "" on refusal
            ctx := context.WithValue(r.Context(), hostKey{}, id)
            if id != uuid.Nil {
                ctx = httpx.WithOrigin(ctx, "https://"+host) // mailed links lead back here
            }
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
    o.WorkspaceScope = func(t tenancy.Service) tenancy.Scope {
        return tenancy.Scope{Service: t, Implicit: true, Select: func(ctx context.Context, _ sqlc.User, requested uuid.UUID) (uuid.UUID, error) {
            id, _ := ctx.Value(hostKey{}).(uuid.UUID)
            if id == uuid.Nil || (requested != uuid.Nil && requested != id) {
                return uuid.Nil, tenancy.ErrWorkspaceNotFound
            }
            return id, nil
        }}
    }
    return nil
}
```

## Verification

Test equivalent case/port/dot forms, unregistered aliases, inactive mappings, malformed hosts and the public response fields before login. Request a password reset on each host and on an unregistered one: the links lead to that host and to `PUBLIC_URL`. Test spoofed forwarded host from a direct client versus the trusted ingress. With two registered hosts, deny anonymous and nonmember access, mismatched paths for a dual member, and foreign resource IDs.
