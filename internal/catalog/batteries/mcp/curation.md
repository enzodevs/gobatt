# Curation review, 2026-11-30

## 2. MCP — ADOPT · MCP battery

Use the **official Go SDK** for typed client/server sessions and transports. It aligns with the specification; MCP is not needed for purely in-process tools.
- **Evidence:** [`github.com/modelcontextprotocol/go-sdk` v1.8.0](https://proxy.golang.org/github.com/modelcontextprotocol/go-sdk/@v/v1.8.0.info) (2026-09-14; Go ≥1.25.0). [Apache-2.0 / residual MIT (transition); 5,411 stars; last commit 2026-11-27](https://github.com/modelcontextprotocol/go-sdk); [issues 45 open / 25 closed](https://github.com/modelcontextprotocol/go-sdk/issues). OSV 0; [Scorecard 9.4](https://api.securityscorecards.dev/projects/github.com/modelcontextprotocol/go-sdk).
- [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go): credible existing-server choice, but no migration or compatibility advantage for a new template.
- Risk: connecting a server grants a new trust relationship. Authenticate remote peers and scope capabilities per workspace; the client's permission mode decides what runs unattended. MCP descriptions are data, not policy.
