-- +goose Up
ALTER TABLE turns ADD COLUMN submission text, ADD COLUMN state text NOT NULL DEFAULT 'complete' CHECK(state IN ('running','pending','complete','interrupted')), ADD COLUMN started_at timestamptz NOT NULL DEFAULT now();
UPDATE turns SET state='interrupted' WHERE incomplete;
ALTER TABLE turns ADD UNIQUE(workspace_id,conversation_id,id), ADD UNIQUE(workspace_id,conversation_id,user_id,submission);
CREATE UNIQUE INDEX turns_active ON turns(workspace_id,conversation_id) WHERE state IN ('running','pending');
CREATE INDEX turns_meter ON turns(workspace_id,started_at);
ALTER TABLE messages ADD COLUMN turn_id uuid, ADD UNIQUE(workspace_id,conversation_id,id,role), ADD FOREIGN KEY(workspace_id,conversation_id,turn_id) REFERENCES turns(workspace_id,conversation_id,id);
ALTER TABLE approvals ALTER COLUMN message_id DROP DEFAULT, ALTER COLUMN message_id DROP NOT NULL, ADD COLUMN message_role text NOT NULL DEFAULT 'assistant' CHECK(message_role='assistant'), ADD UNIQUE(workspace_id,id);
-- Preserve the audit record but retire any legacy grant without its scoped assistant.
UPDATE approvals a SET message_id=NULL,approved=coalesce(approved,false) WHERE NOT EXISTS (SELECT 1 FROM messages m WHERE (m.workspace_id,m.conversation_id,m.id,m.role)=(a.workspace_id,a.conversation_id,a.message_id,'assistant'));
ALTER TABLE approvals ADD CHECK(message_id IS NOT NULL OR approved IS NOT NULL), ADD FOREIGN KEY(workspace_id,conversation_id,message_id,message_role) REFERENCES messages(workspace_id,conversation_id,id,role) ON DELETE CASCADE;
ALTER TABLE notes ADD FOREIGN KEY(workspace_id,id) REFERENCES approvals(workspace_id,id);
-- +goose Down
-- Forward-only: rolling back would discard admission identities and audit associations.
DO $$ BEGIN RAISE EXCEPTION 'turn audit migration requires a forward repair'; END $$;
