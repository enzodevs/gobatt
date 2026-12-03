# Add pages, data and sign-in to the web app

`web/` is a Vite + React + TypeScript app that the Go server serves from `WEB_DIR` on the API origin. It is product code: edit pages and styles freely. Keep `internal/web` (the static handler) as is.

**Develop.** Run `scripts/dev.sh` for the API, then `pnpm --dir web dev` in a second terminal and open Vite's URL. Vite proxies `/api` to the server's `HTTP_ADDR` (read from the environment, `.env`, then `.env.example`) and keeps the browser's Host, so cookies and cross-origin protection work as in production. Leave `WEB_DIR` empty in development. For OIDC or email links, set `PUBLIC_URL` to Vite's origin. Never add CORS or a token store for the app.

**Data.** Add a Huma operation through `options.Routes` in `cmd/server/app.go`, run `scripts/gen.sh`, and call it with `api.GET("/api/...")` from `web/src/lib/api.ts`: paths, parameters and bodies are typed from `api/schema.d.ts`. Wrap each call in a TanStack Query hook next to the others in `web/src/lib/session.ts`: `unwrap` the result, pass the query's `signal`, and key private data under `keys.account` with the account and workspace IDs (`["account", account, "workspace", id, "invoices"]`) so sign-out and account changes drop it. After a mutation, `invalidateQueries` the keys it changed. Do not retry 4xx answers. Show the API's own 403 and 404 rather than guessing permissions in the browser; the server stays the authority.

**Pages.** Add a `<Route>` under the shell in `web/src/app.tsx` and a file in `web/src/pages/`. Pages inside the shell get the account from `useAccount()`. Any path outside `/api` reloads into the app, so deep links work; give unknown routes the `NotFound` page. A missing file with an extension is a 404, so reference assets that exist.

**Sign-in.** Replace `web/src/pages/signed-out.tsx`. With `auth-password`, post to the login operation in the contract, then `invalidateQueries({ queryKey: keys.me })`; with `auth-oidc`, link to its start route (a full navigation, not fetch). To return to the page the user wanted, keep the location in router state when rendering the signed-out page.

**Ship.** The Dockerfile builds `web/` in a pinned Node stage (frozen lockfile, `api/schema.d.ts` beside it) and copies only `web/dist` to `/srv/web` in the final image. `.dockerignore` keeps host `node_modules` out. `TestBuiltApp` in `internal/web` typechecks and builds the app during `gobatt check`, and `src/lib/contract-guard.ts` fails the typecheck if the client stops being typed. Add Node tests as `web/src/**/*.test.ts` (`pnpm --dir web test`).

If `cmd/server/app.go` sets `HideWorkspaceRoutes`, the workspace pages no longer typecheck: delete them or point them at the product's routes.
