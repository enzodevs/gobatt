# Expose one workspace-scoped tool

Define typed input and output for a read-only tool. Derive workspace membership from the authenticated request before invoking the service. Bind the MCP server to the configured transport and reject unauthenticated requests.

## Lockset dependencies

```sh
go get github.com/modelcontextprotocol/go-sdk@v1.9.0
```

## Verification

Call the tool for two workspaces with the same resource name. Assert each returns only its own row. Run `gobatt check`.
