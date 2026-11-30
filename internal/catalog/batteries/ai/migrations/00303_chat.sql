-- +goose Up
CREATE TABLE conversations(workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,id uuid NOT NULL DEFAULT gen_random_uuid(),title text NOT NULL,PRIMARY KEY(workspace_id,id));
CREATE TABLE messages(seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,id uuid NOT NULL UNIQUE,workspace_id uuid NOT NULL,conversation_id uuid NOT NULL,role text NOT NULL,parts jsonb NOT NULL,model_messages jsonb NOT NULL,FOREIGN KEY(workspace_id,conversation_id) REFERENCES conversations ON DELETE CASCADE);
CREATE INDEX messages_history ON messages(workspace_id,conversation_id,seq);
CREATE TABLE turns(id uuid PRIMARY KEY,workspace_id uuid NOT NULL,conversation_id uuid NOT NULL,user_id uuid NOT NULL REFERENCES users,model text NOT NULL,incomplete boolean NOT NULL DEFAULT true,usage jsonb,FOREIGN KEY(workspace_id,conversation_id) REFERENCES conversations ON DELETE CASCADE);
CREATE TABLE approvals(id uuid PRIMARY KEY,workspace_id uuid NOT NULL,conversation_id uuid NOT NULL,user_id uuid NOT NULL REFERENCES users,tool_call_id text NOT NULL,input text NOT NULL,approved boolean,FOREIGN KEY(workspace_id,conversation_id) REFERENCES conversations ON DELETE CASCADE);
CREATE TABLE notes(id uuid PRIMARY KEY REFERENCES approvals,workspace_id uuid NOT NULL REFERENCES workspaces,body text NOT NULL);
-- +goose Down
DROP TABLE notes,approvals,turns,messages,conversations;
