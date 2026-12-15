# Sell to organisations: who enters, through which door

**The first administrator.** You create the customer, not a public form: set `options.ClosedRegistration`, and write an app command ([console](console.md)) that creates the workspace and mails its first owner an invitation (`auth-password/invitations.md`). Owners invite the rest, or hand out [access codes](access-code.md), which make members.

**One person, several customers.** An account is a person; `memberships` says where they belong. Removing a member ends their access to that workspace at once and leaves the others. Ending every session of a person, as after a theft: raise `users.credential_epoch`.

**Company sign-in (SSO).** With `auth-oidc`, add a customer's OpenID provider in `options.Start`:

```go
return r.Providers.RegisterProvider(ctx, r.Mux, oidcauth.Config{
	Issuer: "https://login.microsoftonline.com/<tenant id>/v2.0", Slug: "acme",
	ClientID: id, ClientSecret: secret, PublicURL: publicURL,
})
```

Then decide in `options.Identity`, which runs at every sign-in:

```go
o.Identity = func(ctx context.Context, tx pgx.Tx, id oidcauth.Identity) (uuid.UUID, error) {
	if id.Provider != "acme" {
		return uuid.Nil, nil // the usual rules
	}
	return shop.Employee(ctx, tx, id.Issuer, id.Subject, id.Claims) // find, create, or refuse
}
```

- Match by `id.Subject`. An address is a claim: Microsoft Entra sends it unverified, so `id.EmailVerified` is false and the usual rules would open an account without one. `TrustEmail: true` lets a provider open **any** account by its address, your other customers' too: only for your own directory.
- Never use Entra's `common` or `organizations` issuer: name one tenant.
- To make SSO compulsory, refuse other `in.Method`s for that customer's people in `options.SignIn` ([sign-in](sign-in.md)), and keep one administrator who may still use a passkey.

Providers are read at startup. When customers configure their own, or ask for SAML or directory sync (SCIM), put an identity broker in front (Keycloak, Zitadel, WorkOS) and register it as the one provider. Do not write SAML.

## Verification

With a test provider: an employee of one customer cannot open an account of another by having its address; someone removed from the directory is refused at the next sign-in; a password no longer enters where SSO is compulsory.
