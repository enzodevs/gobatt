# Accept an invitation

`internal/invite/accept.go`, after `invitations-service.md`. The mailed link proves the address, so a new account starts confirmed. It is no login: whoever holds an existing account's link must also be signed in as that account. Only a valid token reaches the password hash.

```go
package invite

type acceptIn struct {
	auth.Public
	Body struct {
		Token    string `json:"token" maxLength:"128"`
		Password string `json:"password,omitempty" minLength:"12" maxLength:"1024"`
	}
}

func (s Service) accept(ctx context.Context, in *acceptIn) (*struct{}, error) {
	me, err := s.Auth.User(ctx)
	if err != nil {
		me = sqlc.User{} // signed out
	}
	var created sqlc.User
	err = pgx.BeginFunc(ctx, s.Auth.Pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		inv, err := q.ConsumeInvitation(ctx, password.TokenDigest(in.Body.Token))
		if errors.Is(err, pgx.ErrNoRows) {
			return errLink
		}
		if err != nil {
			return err
		}
		account, err := q.LockAccount(ctx, inv.Email)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		id := account.ID
		// A pending account was registered and never confirmed: nobody's yet.
		if id == uuid.Nil || account.Pending {
			if id, err = claim(ctx, q, id, inv.Email, in.Body.Password); err != nil {
				return err
			}
			if created, err = q.GetUser(ctx, id); err != nil {
				return err
			}
		} else if id != me.ID {
			return errSignIn
		}
		if err := q.VerifyUser(ctx, id); err != nil {
			return err
		}
		return q.JoinWorkspace(ctx, sqlc.JoinWorkspaceParams{WorkspaceID: inv.WorkspaceID, UserID: id, Role: inv.Role})
	})
	if err != nil {
		return nil, answer(err) // the rollback keeps the invitation
	}
	if created.ID != uuid.Nil {
		_, err = s.Auth.Enter(ctx, created.ID, created.CredentialEpoch, "invitation")
		return new(struct{}), err
	}
	return new(struct{}), nil
}

// claim gives the address an account with the chosen password.
func claim(ctx context.Context, q *sqlc.Queries, id uuid.UUID, email, chosen string) (uuid.UUID, error) {
	if chosen == "" {
		return id, errPassword
	}
	encoded, err := password.Encode(chosen)
	if err != nil {
		return id, errPassword
	}
	if id == uuid.Nil {
		u, err := q.CreateUser(ctx, email)
		if err != nil {
			return id, err
		}
		id = u.ID
	}
	return id, errors.Join(
		q.SetPassword(ctx, sqlc.SetPasswordParams{UserID: id, Encoded: encoded}),
		q.SetPending(ctx, sqlc.SetPendingParams{UserID: id, Pending: false}),
		q.RevokeGrants(ctx, sqlc.RevokeGrantsParams{UserID: id, Purpose: "verify"}),
	)
}

// Register adds the routes.
func (s Service) Register(api huma.API) {
	const path = "/api/workspaces/{workspace}/invitations"
	auth.Post(api, s.Auth, path, s.invite)
	auth.Get(api, s.Auth, path, s.list)
	auth.Delete(api, s.Auth, path+"/{invitation}", s.revoke)
	auth.Post(api, s.Auth, "/api/invitations/accept", s.accept)
}
```

`options.Provision` does not run: the invitation says where the person belongs.

## Verification

Run the tests listed in `invitations.md` through `accounts.Handler`.
