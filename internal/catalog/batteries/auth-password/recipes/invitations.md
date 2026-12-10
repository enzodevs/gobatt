# Invite people to a workspace

The battery registers the routes; nothing to wire. Set `options.ClosedRegistration = true` when invitations are the only way in.

Owners and admins of a workspace invite; only owners invite owners and admins, and the inviter's own address must be confirmed.

- `POST .../invitations` `{email, role}` mails a link valid for a week. Asking again keeps the same invitation and link, updates the role and mails again (5 mails a day per address, 300 invitations an hour per person).
- `GET .../invitations` lists pending ones; `DELETE .../invitations/{id}` revokes one.
- The link is `/account/invite#<token>`. The page posts `{token}` to `/api/auth/invitations/open` and gets workspace, email, role and `account`. Without an account, ask for a password and post `{token, password}` to `/api/auth/invitations/accept`: the person is signed in. With one, they sign in first, then post `{token}`. The link works once.

Paths follow `options.WorkspaceScope`: `/api/invitations` when the workspace is implicit. `AddMember` still enrolls people directly.

`options.InvitationEmail` sets the mail's subject and introduction. With several hosts, follow the core `verified-host` recipe: the link leads to the host the invitation was sent from.

## Verification

Invite an address without an account and one with an account, accept both, and confirm the roles; a second use of either link answers 400 `auth.invalid_link`. Then run `gobatt check`.
