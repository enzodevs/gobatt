# Stream the agent into the web app

The `ai` battery serves `POST /api/agent` as an AI SDK UI message stream. Consume it with the SDK, not with `api` or TanStack Query: the JSON client would wait for the whole body.

Add the client pinned to the reducer the gate checks (`tools/reducer/package.json`): `pnpm --dir web add ai@7.0.184 @ai-sdk/react@4.0.189` (that release depends on exactly `ai@7.0.184`; recheck with `npm view @ai-sdk/react@<v> dependencies` when the reducer pin moves). Only projects with `ai` install it.

```tsx
import { useChat } from "@ai-sdk/react";
import { DefaultChatTransport } from "ai";

// Render as <Chat key={workspace} workspace={workspace} />: a new key starts a fresh chat.
function Chat({ workspace }: { workspace: string }) {
  const [transport] = useState(
    () => new DefaultChatTransport({ api: "/api/agent", credentials: "same-origin", body: { workspace } }),
  );
  const { messages, sendMessage, status, stop, error } = useChat({ transport });
  // ...
}
```

The transport posts `{workspace, messages}` (add `model` to `body` to pick one of `AI_MODELS`); the server checks membership and answers 404 for a workspace the account cannot use, 429 at capacity. Render `error` as an error with a retry, never as a model reply. The `key` remount starts a fresh chat on a workspace switch; call `stop()` from an effect cleanup so a stream from the old workspace is aborted, and when the user cancels. Render `message.parts`: `text` parts stream as they arrive, `tool-*` parts carry `state` and `output`.

The endpoint is stateless: the client sends the history each turn. For saved conversations, follow the `chat` recipe, which owns a different endpoint and sends only the new message and a request ID.

Test offline: with `AI_FAKE=1` the fake model echoes, and `tool:<name> <text>` calls a tool. Add a page test in `web/src/**/*.test.ts` for any parsing you write, and keep `TestAgentStream` green for the wire.
