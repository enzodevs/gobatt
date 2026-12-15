# Let an organisation hand out access codes

A customer (a school) gives each person a code, which opens an account in its workspace without an email. The person may then add an address, Google or a passkey. Adapt who may issue and what the code grants.

`internal/db/migrations/app/1000002_access_codes.sql`:

```sql
-- +goose Up
CREATE TABLE access_codes (
  digest bytea PRIMARY KEY,
  workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
  user_id uuid REFERENCES users ON DELETE CASCADE, -- set: lets this person back in
  expires_at timestamptz NOT NULL
);
-- +goose Down
DROP TABLE access_codes;
```

`internal/db/queries/app/access_codes.sql`:

```sql
-- name: IssueAccessCode :exec
INSERT INTO access_codes (digest, workspace_id, user_id, expires_at) VALUES ($1, $2, $3, now() + interval '30 days');
-- name: ReturningUser :one
SELECT * FROM users u WHERE u.id = sqlc.arg(user_id) AND u.email IS NULL
  AND EXISTS (SELECT FROM memberships m WHERE m.user_id = u.id AND m.workspace_id = sqlc.arg(workspace_id))
  AND NOT EXISTS (SELECT FROM memberships m WHERE m.user_id = u.id AND m.workspace_id <> sqlc.arg(workspace_id));
-- name: SpendAccessCode :one
DELETE FROM access_codes WHERE digest = $1 AND expires_at > now() RETURNING workspace_id, user_id;
```

`internal/<product>/access.go`:

```go
var errCode = problem.Define(http.StatusUnauthorized, "access.invalid_code", "wrong, used or expired code")

// NewCode is 60 random bits: store its digest, show it once.
func NewCode() (code string, digest []byte) {
	code = rand.Text()[:12]
	return code[:4] + "-" + code[4:8] + "-" + code[8:], digestOf(code)
}

func digestOf(typed string) []byte {
	sum := sha256.Sum256([]byte(strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(typed))))
	return sum[:]
}

type codeIn struct {
	auth.Public
	Body struct {
		Code string `json:"code" maxLength:"40"`
	}
}

func (s *Service) enter(ctx context.Context, in *codeIn) (*auth.AccountOut, error) {
	// Only wrong codes count: a whole school may share one address.
	tries := "access-code:" + httpx.Client(ctx)
	if ok, err := s.Auth.Limits.Allow(ctx, tries, 100, time.Hour); err != nil || !ok {
		return nil, huma.Error429TooManyRequests("too many attempts")
	}
	var user sqlc.User
	err := pgx.BeginFunc(ctx, s.Auth.Pool, func(tx pgx.Tx) error {
		q := s.Auth.Q.WithTx(tx)
		code, err := q.SpendAccessCode(ctx, digestOf(in.Body.Code))
		if errors.Is(err, pgx.ErrNoRows) {
			return errCode
		}
		if err != nil {
			return err
		}
		if code.UserID.Valid {
			user, err = q.ReturningUser(ctx, sqlc.ReturningUserParams{UserID: code.UserID.Bytes, WorkspaceID: code.WorkspaceID})
			if errors.Is(err, pgx.ErrNoRows) {
				return errCode
			}
			return err
		}
		if user, err = q.CreateUser(ctx, ""); err != nil {
			return err
		}
		return q.AddMember(ctx, sqlc.AddMemberParams{WorkspaceID: code.WorkspaceID, UserID: user.ID, Role: "member"})
	})
	if status, ok := errors.AsType[huma.StatusError](err); ok {
		return nil, status
	}
	if err != nil {
		return nil, huma.Error503ServiceUnavailable("sign-in unavailable")
	}
	if err := s.Auth.Limits.Return(ctx, time.Hour, tries); err != nil {
		slog.ErrorContext(ctx, "attempt not taken back", "error", err)
	}
	return s.Auth.Enter(ctx, user.ID, user.CredentialEpoch, "access-code")
}
```

- Issue codes in an operation that checks the workspace role. For someone who lost the way in, issue one with their `user_id`. `ReturningUser` refuses it, when used, once they have an address or another workspace: the code opens the whole account.
- Whoever `options.SignIn` then refuses has spent the code and is already a member: issue the next one with their `user_id`, or they become two people.

## Verification

A code works once and only one of two simultaneous uses wins; an expired one is refused; one for a person who since joined another workspace too; 101 wrong codes from one address answer 429 while correct ones do not count.
