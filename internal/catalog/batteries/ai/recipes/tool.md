# Add a read-only workspace tool

For a pure computation, use `genkit.DefineTool` like `echo` in `internal/ai/models.go`. For tenant data use `DefineScoped`: the workspace comes from the authenticated server turn, never model input.

## Example: find bookmarks

In `internal/ai/models.go`, add a typed service callback to `Scope`:

```go
type BookmarkQuery struct { Query string `json:"query"` }
type BookmarkHit struct { Title string `json:"title"` }
// Inside Scope:
Bookmarks func(context.Context, uuid.UUID, string) ([]BookmarkHit,error)
```

Define the tool in `New` and include `bookmarks` in `refs`. Only advertised reads can run directly; registered consequential actions require the separate approval path.

```go
bookmarks := DefineScoped(g,"findBookmarks","Find bookmarks in this workspace",
    func(ctx context.Context,s Scope,w uuid.UUID,in BookmarkQuery)([]BookmarkHit,error){
        if s.Bookmarks==nil { return nil,errors.New("bookmarks unavailable") }
        if in.Query=="" || len(in.Query)>512 { return nil, errors.New("invalid query") }
        return s.Bookmarks(ctx,w,in.Query)
    })
```

In `cmd/server/batteries_gen.go`, supply your workspace-filtered database lookup at boot:

```go
chatService.Scope = ai.Scope{Search:docs.Search, Bookmarks:bookmarkService.Search}
```

`turn.run` binds all callbacks once with `ai.Scoped(ctx,t.input.Workspace,t.s.Scope)`. No chat dispatcher or browser renderer edit is needed to return ordinary structured data. A missing scope is an error, not an invitation to search all tenants.

## Prove isolation

Follow `TestWorkspaceToolScope` in `internal/ai/models_test.go`: two workspaces, the same search term, different private results. Run the registered tool with each bound context and inspect its returned JSON. Re-run it with no scope and require an error. In the feature's database test, seed the actual tables and verify both sides of the SQL filter. Extend `TestFakeStream` to compare emitted and persisted tool output through the lock-matched reducer.

```sh
scripts/gen.sh
scripts/check.sh
scripts/e2e.sh
```

Never accept a workspace ID from the model or use a mutable global “current workspace”. Put side effects behind the approval registry, not a read-only callback.
