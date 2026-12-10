# The invitation service

`internal/invite/invite.go`, for the tables and wiring in `invitations.md`. Change `mayInvite` to your rule. Products with an implicit workspace drop the `workspace` path parameter.

```go
// Package invite adds people to a workspace by mailed, single-use link.
package invite

const Job = "invitation"

var (
	errRole     = problem.Define(http.StatusForbidden, "invitation.role_forbidden", "only an owner may invite managers")
	errOften    = problem.Define(http.StatusTooManyRequests, "invitation.too_many", "invited too often today")
	errLink     = problem.Define(http.StatusBadRequest, "invitation.invalid_link", "invalid or expired invitation")
	errSignIn   = problem.Define(http.StatusConflict, "invitation.sign_in_required", "sign in with the invited address")
	errPassword = problem.Define(http.StatusUnprocessableEntity, "invitation.password_required", "choose a password")
)

type Service struct {
	Auth   *auth.Service
	Access tenancy.Scope
	Jobs   *jobs.Service
}

func mayInvite(m tenancy.Membership, role tenancy.Role) error {
	if !m.Role.Manages() {
		return tenancy.ErrManagersOnly
	}
	if m.Role != tenancy.Owner && role != tenancy.Member {
		return errRole
	}
	return nil
}

type inviteIn struct {
	auth.SessionOnly
	Workspace uuid.UUID `path:"workspace"`
	Body      struct {
		Email string       `json:"email" format:"email" maxLength:"254"`
		Role  tenancy.Role `json:"role" enum:"owner,admin,member"`
	}
}

func (s Service) invite(ctx context.Context, in *inviteIn) (*struct{}, error) {
	m, err := s.Access.Member(ctx, in.Workspace)
	if err != nil {
		return nil, err
	}
	if err := mayInvite(m, in.Body.Role); err != nil {
		return nil, err
	}
	email := strings.ToLower(in.Body.Email)
	return new(struct{}), answer(pgx.BeginFunc(ctx, s.Auth.Pool, func(tx pgx.Tx) error {
		if ok, err := ratelimit.AllowIn(ctx, tx, "invite:"+email, 5, 24*time.Hour); err != nil {
			return err
		} else if !ok {
			return errOften
		}
		id, err := sqlc.New(tx).SaveInvitation(ctx, sqlc.SaveInvitationParams{WorkspaceID: m.Workspace.ID, Email: email, Role: string(in.Body.Role)})
		if err != nil {
			return err
		}
		return jobs.EnqueueTx(s.Jobs, tx, Job, Mail{ID: id, Origin: httpx.Origin(ctx)}, "")
	}))
}

// answer keeps an unexpected error's text out of the response.
func answer(err error) error {
	if _, ok := errors.AsType[huma.StatusError](err); err == nil || ok {
		return err
	}
	return huma.Error500InternalServerError("invitations unavailable")
}

type Mail struct {
	ID     uuid.UUID `json:"id"`
	Origin string    `json:"origin"` // the verified host it was sent from
}

type Mailer struct {
	Queries *sqlc.Queries
	Mail    *mail.Mailer
	Key     []byte
	Origin  string
}

func (w Mailer) Work(ctx context.Context, a Mail) error {
	token, digest := password.LinkToken(w.Key, "invitation/"+a.ID.String())
	email, err := w.Queries.ArmInvitation(ctx, sqlc.ArmInvitationParams{ID: a.ID, Digest: digest})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // revoked, accepted or expired since
	}
	if err != nil {
		return err
	}
	return w.Mail.Send(ctx, email, "You are invited", "Open this link to accept:\n\n"+cmp.Or(a.Origin, w.Origin)+"/account/invite#"+token)
}

type listIn struct {
	auth.SessionOnly
	Workspace uuid.UUID `path:"workspace"`
}

type invitation struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	Role  string    `json:"role"`
}

type listOut struct {
	Body []invitation `nullable:"false"`
}

func (s Service) list(ctx context.Context, in *listIn) (*listOut, error) {
	m, err := s.Access.Member(ctx, in.Workspace)
	if err != nil {
		return nil, err
	}
	if !m.Role.Manages() {
		return nil, tenancy.ErrManagersOnly
	}
	rows, err := s.Auth.Q.ListInvitations(ctx, m.Workspace.ID)
	out := &listOut{Body: []invitation{}}
	for _, row := range rows {
		out.Body = append(out.Body, invitation(row))
	}
	return out, answer(err)
}

type revokeIn struct {
	auth.SessionOnly
	Workspace  uuid.UUID `path:"workspace"`
	Invitation uuid.UUID `path:"invitation"`
}

func (s Service) revoke(ctx context.Context, in *revokeIn) (*struct{}, error) {
	m, err := s.Access.Member(ctx, in.Workspace)
	if err != nil {
		return nil, err
	}
	if !m.Role.Manages() {
		return nil, tenancy.ErrManagersOnly
	}
	n, err := s.Auth.Q.RevokeInvitation(ctx, sqlc.RevokeInvitationParams{WorkspaceID: m.Workspace.ID, ID: in.Invitation})
	if err == nil && n == 0 {
		err = huma.Error404NotFound("invitation not found")
	}
	return new(struct{}), answer(err)
}
```

Next, `invitations-accept.md`.
