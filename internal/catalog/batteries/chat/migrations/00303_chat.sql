-- +goose Up
CREATE TABLE conversations (
 workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
 id uuid NOT NULL DEFAULT uuidv7(),
 title text NOT NULL,
 updated_at timestamptz NOT NULL DEFAULT now(),
 deleted boolean NOT NULL DEFAULT false,
 PRIMARY KEY(workspace_id,id)
);
CREATE TABLE turns (
 id uuid PRIMARY KEY,
 workspace_id uuid NOT NULL,
 conversation_id uuid NOT NULL,
 user_id uuid NOT NULL REFERENCES users,
 model text NOT NULL,
 incomplete boolean NOT NULL DEFAULT true,
 usage jsonb,
 submission text,
 state text NOT NULL DEFAULT 'complete' CHECK(state IN ('running','pending','complete','interrupted')),
 started_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY(workspace_id,conversation_id) REFERENCES conversations ON DELETE CASCADE,
 UNIQUE(workspace_id,conversation_id,id),
 UNIQUE(workspace_id,conversation_id,user_id,submission)
);
CREATE UNIQUE INDEX turns_active ON turns(workspace_id,conversation_id) WHERE state IN ('running','pending');
CREATE INDEX turns_running_age ON turns(started_at) WHERE state='running';
CREATE INDEX turns_meter ON turns(workspace_id,started_at);
CREATE TABLE messages (
 seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 id uuid NOT NULL UNIQUE,
 workspace_id uuid NOT NULL,
 conversation_id uuid NOT NULL,
 role text NOT NULL,
 parts jsonb NOT NULL,
 model_messages jsonb NOT NULL,
 turn_id uuid,
 replaced boolean NOT NULL DEFAULT false,
 UNIQUE(workspace_id,conversation_id,id,role),
 FOREIGN KEY(workspace_id,conversation_id) REFERENCES conversations ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,conversation_id,turn_id) REFERENCES turns(workspace_id,conversation_id,id)
);
CREATE INDEX messages_history ON messages(workspace_id,conversation_id,seq);
CREATE TABLE approvals (
 id uuid PRIMARY KEY,
 workspace_id uuid NOT NULL,
 conversation_id uuid NOT NULL,
 user_id uuid NOT NULL REFERENCES users,
 tool_call_id text NOT NULL,
 input jsonb NOT NULL CHECK(jsonb_typeof(input)='object'),
 approved boolean,
 message_id uuid NOT NULL,
 model_ref text NOT NULL,
 message_role text NOT NULL DEFAULT 'assistant' CHECK(message_role='assistant'),
 tool_name text NOT NULL CHECK(tool_name <> ''),
 FOREIGN KEY(workspace_id,conversation_id) REFERENCES conversations ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,conversation_id,message_id,message_role) REFERENCES messages(workspace_id,conversation_id,id,role) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE approvals, messages, turns, conversations;
