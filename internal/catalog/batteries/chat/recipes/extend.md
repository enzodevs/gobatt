# Build durable conversations on the ai agent

The `ai` battery streams a stateless turn: `POST /api/agent` receives the client's messages, runs up to 24 tool steps and writes AI SDK UI message stream v1. Build a product chat on top of it only when users must reload, share or audit conversations.

## Storage

Add app migrations for `conversations(workspace_id, id, title, deleted, updated_at)` and `messages(workspace_id, conversation_id, id, role, parts jsonb, created_at)`, keyed and foreign-keyed by workspace. Store each message as the UI parts the client renders, so a reload reproduces the live stream. Every sqlc query filters by the workspace resolved from `tenancy.Scope`.

## A turn

Copy `ai.Agent.run` into an owned `internal/chat` handler. Load history from the database instead of the request; accept only the new user text plus a client request ID, and make the request ID unique per conversation so a retried POST does not start a second turn. Append each `ui.Frame` you stream to a parts slice and persist the assistant message when the turn settles, including failed and aborted turns (`state: "output-error"`, finish reason). A test should compare the persisted parts with what the pinned reducer (`tools/reducer`) builds from the live wire.

## Admission and limits

Allow one active turn per conversation with a row lock or a `turns` table with a unique pending row. Count turns per workspace per UTC day in Postgres and refuse with 429 above the configured limit; read token usage from `resp.Usage` and store it per step.

## Autonomy

Agents act by default: every tool runs when the model calls it, as in coding agents' auto mode. Per-write approval trains users to click blindly and agents to stall. Use three layers:

1. **Judgment.** One system-prompt rule: act on what the user asked and on reversible changes inside the workspace; before an irreversible effect outside it (sending to third parties, paying, deleting), say what you will do and wait for the reply, unless a standing instruction covers it.
2. **Standing instructions.** Add `agent_notes(workspace_id, id, user_id, text, conversation_id, message_id, created_at, revoked_at)` and a `remember` tool. When the user says "from now on, do X without asking", the agent stores the user's words and source message; the tool accepts only a literal excerpt of the current user message and refuses a question, which models otherwise save as orders. Load active notes into every turn's system prompt; asked why it acted, the agent quotes the note, date and source. Users list and revoke notes; revocation applies from the next turn.
3. **Hard confirmation, only where the product or the law demands it** (a payment, a message to a third party). Stream `tool-approval-request`, store the proposed input as a pending row, and execute only from an authenticated decision endpoint in the transaction that settles the row; use a `jobs` workflow when the decision may arrive after a restart.

The persisted message parts are the audit trail.

## Verification

Test another workspace's conversation ID, a duplicate request ID, a second concurrent turn, the daily limit, a write tool that runs without confirmation, a standing instruction stored with its source message and then revoked, a hard-confirmation replay (when the product has one) and a reload that matches the live stream. Run `gobatt check`.
