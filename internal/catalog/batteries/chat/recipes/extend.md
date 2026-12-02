# Build durable conversations on the ai agent

The `ai` battery streams a stateless turn: `POST /api/agent` receives the client's messages, runs at most four tool steps and writes AI SDK UI message stream v1. Build a product chat on top of it only when users must reload, share or audit conversations.

## Storage

Add app migrations for `conversations(workspace_id, id, title, deleted, updated_at)` and `messages(workspace_id, conversation_id, id, role, parts jsonb, created_at)`, keyed and foreign-keyed by workspace. Store each message as the UI parts the client renders, so a reload reproduces the live stream. Every sqlc query filters by the workspace resolved from `tenancy.Scope`.

## A turn

Copy `ai.Agent.run` into an owned `internal/chat` handler. Load history from the database instead of the request; accept only the new user text plus a client request ID, and make the request ID unique per conversation so a retried POST does not start a second turn. Append each `ui.Frame` you stream to a parts slice and persist the assistant message when the turn settles, including failed and aborted turns (`state: "output-error"`, finish reason). A test should compare the persisted parts with what the pinned reducer (`tools/reducer`) builds from the live wire.

## Admission and limits

Allow one active turn per conversation with a row lock or a `turns` table with a unique pending row. Count turns per workspace per UTC day in Postgres and refuse with 429 above the configured limit; read token usage from `resp.Usage` and store it per step.

## Approvals

A tool that writes must not run on the model's word. Register it as a tool that returns "approval required", store the proposed input as a pending approval row, stream `tool-approval-request`, and execute the write only from an authenticated decision endpoint, inside one transaction that also settles the approval. Use a durable workflow from the `jobs` battery when the decision may arrive after a restart.

## Verification

Test another workspace's conversation ID, a duplicate request ID, a second concurrent turn, the daily limit, an approval replay and a reload that matches the live stream. Run `gobatt check`.
