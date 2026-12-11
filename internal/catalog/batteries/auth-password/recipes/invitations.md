# Invite people to a workspace

Who may invite whom is your product's rule, so this is code to copy: the tables here, the service in `invitations-service.md`. It mails a single-use link that lasts a week and stores only a digest of its token. Add `options.ClosedRegistration = true` if invitations are the only way in.

`internal/db/migrations/app/1000002_invitations.sql` (the next free number):

```sql
-- +goose Up
CREATE TABLE invitations (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
  email text NOT NULL,
  role text NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
  digest bytea UNIQUE, -- null until the mail is sent
  expires_at timestamptz NOT NULL,
  UNIQUE (workspace_id, email)
);
-- +goose Down
DROP TABLE invitations;
```

`internal/db/queries/app/invitations.sql`; asking again renews the same invitation and link:

```sql
-- name: SaveInvitation :one
INSERT INTO invitations (workspace_id, email, role, expires_at)
VALUES ($1, lower(sqlc.arg(email)), $2, now() + interval '7 days')
ON CONFLICT (workspace_id, email) DO UPDATE SET role = EXCLUDED.role, expires_at = EXCLUDED.expires_at
RETURNING id;
-- name: ListInvitations :many
SELECT id, email, role FROM invitations WHERE workspace_id = $1 AND expires_at > now() ORDER BY email;
-- name: RevokeInvitation :execrows
DELETE FROM invitations WHERE workspace_id = $1 AND id = $2;
-- name: ArmInvitation :one
UPDATE invitations SET digest = $2 WHERE id = $1 AND expires_at > now() RETURNING email;
-- name: ConsumeInvitation :one
DELETE FROM invitations WHERE digest = $1 AND expires_at > now() RETURNING workspace_id, email, role;
-- name: JoinWorkspace :exec
INSERT INTO memberships (workspace_id, user_id, role) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;
```

In `cmd/server/app.go`:

```go
// configure
o.Routes = func(api huma.API, r registries) {
	invite.Service{Auth: r.Auth, Access: r.Access, Jobs: r.Jobs}.Register(api)
}

// registerApp
key, err := password.DeliveryKey()
if err != nil {
	return err
}
cfg, err := config.Load()
if err != nil {
	return err
}
mailer := invite.Mailer{Queries: r.Queries, Mail: r.Mail, Key: key, Origin: cfg.PublicURL}
return jobs.Register(r.Jobs, invite.Job, mailer.Work)
```

**The page.** The link is `/account/invite#<token>`; make it public. Keep the token in the fragment, and wait for a press before posting: mail scanners open links. Post `{token}` to `/api/invitations/accept`, then follow the answer's `code`: `invitation.password_required` (a new person: ask for a password and post both; the answer signs them in) or `invitation.sign_in_required` (sign in, then post `{token}` again).

## Verification

Test: a new address and an existing account both join with the invited role; the link alone does not enter an existing account, nor does another account; a second use, an expired and a revoked link answer 400; an admin cannot invite an owner; a manager of another workspace gets 404. Run `gobatt check`.
