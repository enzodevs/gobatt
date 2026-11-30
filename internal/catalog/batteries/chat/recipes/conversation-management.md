# Rename or delete a conversation

Resolve the authenticated workspace and enforce the application's edit policy. Rename with a bounded title. For deletion, lock the scoped conversation, refuse while any turn or approval is pending, and mark it deleted. Use the existing deleted flag so historical rows and audit IDs remain intact.
Test another tenant's ID, an active turn and repeated deletion. Run scripts/gen.sh to refresh the API contract.

For a shared library, set `options.WorkspaceScope = func(t tenancy.Service) tenancy.Scope { return tenancy.FixedWorkspace(t, id) }` in `cmd/server/app.go`. Supply the trusted workspace ID and provision memberships. Chat and documents then omit the workspace path segment. A custom `Scope.Select` receives the authenticated user before the membership check.
