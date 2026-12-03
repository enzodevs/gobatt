# Select a workspace by verified host

Provision a product domains table with a unique canonical hostname, workspace FK and active/verified state. Verify domain control before activation; deactivate on loss or reassignment. Look up exact active mappings to active workspaces. Don't infer a workspace from a suffix or treat www as an alias unless registered separately.

Use the same normalizer for registration and requests: accept DNS hostnames in ASCII (pre-register IDNs as A-labels), lowercase, strip a valid optional port and one terminal dot, reject invalid labels, lists, empty hosts and malformed ports. Use the request Host. Accept a forwarded host only from a configured ingress verified by the immediate connection, which strips client-supplied forwarding headers and sets one authoritative value. Reject ambiguous input.

Resolve once into request context. Before login, expose only a dedicated public projection (e.g. display name and public logo); no membership list, settings or private assets. Fail closed on unknown/inactive domains. For private routes, use `tenancy.Scope.Select` to return the registered workspace; if requested path UUID is nonzero and disagrees, return 404, even for a dual member. Call Scope.Member afterward through the normal route flow: selection is not authorization. Scope every resource query. Never route payment webhooks by browser host.

## Verification

Test equivalent case/port/dot forms, unregistered aliases, inactive mappings, malformed hosts and the public response fields before login. Test spoofed forwarded host from a direct client versus the trusted ingress. With two registered hosts, deny anonymous and nonmember access, mismatched paths for a dual member, and foreign resource IDs.
