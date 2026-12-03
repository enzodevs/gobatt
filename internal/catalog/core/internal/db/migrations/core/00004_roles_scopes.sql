-- +goose Up
-- Workspace roles. The only member of a workspace is its owner; a workspace
-- that already has several members keeps them as members until an operator
-- names the owner (UPDATE memberships SET role='owner' WHERE ...).
ALTER TABLE memberships ADD COLUMN role text NOT NULL DEFAULT 'member' CHECK(role IN ('owner','admin','member'));
UPDATE memberships m SET role='owner' WHERE (SELECT count(*) FROM memberships o WHERE o.workspace_id=m.workspace_id)=1;

-- API tokens are bound to one workspace and an explicit list of scopes.
-- Tokens minted before this migration had neither: they are revoked, not
-- widened. Mint new ones.
UPDATE api_tokens SET revoked_at=now() WHERE revoked_at IS NULL;
ALTER TABLE api_tokens
 ADD COLUMN workspace_id uuid REFERENCES workspaces ON DELETE CASCADE,
 ADD COLUMN scopes text[] NOT NULL DEFAULT '{}',
 ADD CONSTRAINT api_tokens_scoped CHECK(revoked_at IS NOT NULL OR (workspace_id IS NOT NULL AND cardinality(scopes)>0));

-- +goose Down
ALTER TABLE api_tokens DROP CONSTRAINT api_tokens_scoped, DROP COLUMN scopes, DROP COLUMN workspace_id;
ALTER TABLE memberships DROP COLUMN role;
