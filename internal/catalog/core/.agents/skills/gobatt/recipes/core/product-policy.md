# Decide who may act on a product record

Put typed predicates such as CanReleaseReview(actor, assignment, review) in `internal/<product>/policy.go`. Core owner/admin/member govern workspace administration, not product roles; [product-roles](product-roles.md) is a skeleton for those. Load reviewer assignments, ownership and publication state from trusted workspace-qualified rows, never a request body.

Use `tenancy.Scope.Member(ctx, requested)` for live membership and token workspace binding. For token-capable routes, implement the input's Authorize with `return s.Scope(ctx, "reviews:release")` on `auth.Session`; register that name with accounts.AllowScopes at startup. This caps token authority; it doesn't grant the user the action. Otherwise keep the route session-only.

Scope list and object queries by workspace and visibility. Return 404 for absent or hidden records (including foreign IDs); 403 for a visible record whose action is forbidden. In one transaction re-read membership, assignment and target state under locks shared with competing writers, check the predicate and mutate through transaction-bound sqlc. An earlier handler check isn't sufficient.

For a DBOS step acting for a user, persist actor, workspace, action, resource and a revocable delegation reference, never a bearer secret. Recheck current credential authority, membership and product policy inside the executing step on each attempt before the effect. If token identity cannot be revalidated, refuse token-delegated jobs. Give system jobs their own explicit authority.

## Verification

Table-test product roles, relationships and state, including a core owner without a reviewer assignment. Exercise hidden vs visible denials, a read-only bearer, concurrent reassignment and no denied writes. Enqueue then revoke, retry the step, and assert no side effect.
