# Expose the product's tools over MCP

Serve the same tools the agent uses (reads and writes) so external agents can drive the product. Mount a streamable HTTP handler on the server mux; accept only bearer API tokens (refuse cookie sessions, so a browser cannot be driven cross-site). Name a scope at startup with `accounts.AllowScopes("mcp:use")` and call `accounts.Scope(ctx, "mcp:use")` first in the handler: a token without it is refused. The token is bound to one workspace: read it with `auth.TokenWorkspace` and check membership with `tenancy.Scope` before any tool runs. Bind the authorized workspace with `ai.Scoped` and run each tool through Genkit so its schema is enforced; return input errors as tool results the model can act on and hide internal faults. Permission prompts belong to the MCP client's mode (auto, ask), not to the server.

## Lockset dependencies

```sh
go get github.com/modelcontextprotocol/go-sdk@v1.9.0
```

## Verification

Call a tool for two workspaces with the same resource name and assert each returns only its own row; assert a request without a bearer token, with a token that lacks the scope or with another workspace's resource is refused; drive one tool through an MCP client session. Run `gobatt check`.
