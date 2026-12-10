# Give members product roles

Workspace roles (owner, admin, member) govern the workspace itself. When members also differ in what they may do in the product (managers edit, staff only check in), copy this skeleton and rename the roles. [product-policy](product-policy.md) covers rules that depend on one record.

`internal/db/migrations/app/1000001_team.sql`: leaving the workspace also deletes the role.

```sql
-- +goose Up
CREATE TABLE team (
  workspace_id uuid NOT NULL,
  user_id uuid NOT NULL,
  role text NOT NULL CHECK (role IN ('manager', 'staff')),
  PRIMARY KEY (workspace_id, user_id),
  FOREIGN KEY (workspace_id, user_id) REFERENCES memberships ON DELETE CASCADE
);
-- +goose Down
DROP TABLE team;
```

`internal/db/queries/app/team.sql`: `FOR SHARE` makes a concurrent demotion wait for the action in progress.

```sql
-- name: TeamRole :one
SELECT role FROM team WHERE workspace_id = $1 AND user_id = $2 FOR SHARE;
-- name: SetTeamRole :exec
INSERT INTO team (workspace_id, user_id, role) VALUES ($1, $2, $3)
ON CONFLICT (workspace_id, user_id) DO UPDATE SET role = EXCLUDED.role;
```

`internal/<product>/policy.go`:

```go
// Role is a product role; "" is a member without one.
type Role string

const (
	Manager Role = "manager"
	Staff   Role = "staff"
)

func (r Role) CanEdit() bool    { return r == Manager }
func (r Role) CanCheckIn() bool { return r == Manager || r == Staff }

// act runs fn in the transaction that checked the caller's role.
func (s *Service) act(ctx context.Context, allowed func(Role) bool, fn func(pgx.Tx, tenancy.Membership) error) error {
	m, err := s.Access.Member(ctx, uuid.Nil) // 404 in another workspace
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		role, err := sqlc.New(tx).TeamRole(ctx, sqlc.TeamRoleParams{WorkspaceID: m.Workspace.ID, UserID: m.User.ID})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if !allowed(Role(role)) {
			return huma.Error403Forbidden("your role does not allow this")
		}
		return fn(tx, m)
	})
}
```

A handler on `s.Access.Routes(api)` then writes through `tx`: `s.act(ctx, Role.CanEdit, func(tx pgx.Tx, m tenancy.Membership) error {...})`. Its queries filter by `m.Workspace.ID`; no matching row is a 404. Only `m.Role.Manages()` (workspace owner or admin) may call SetTeamRole, so the first manager needs no bootstrap.

## Verification

Table-test each role against each action, including a member without a role and a workspace owner without one. Check 404 from another workspace, 403 with no write, and that removing a member removes the role. Hold an action's transaction open and prove a demotion waits for it.
