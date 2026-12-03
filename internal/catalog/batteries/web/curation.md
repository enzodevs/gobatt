# Curation review, 2026-12-03

## Web — ADOPT · same-origin app battery

Ship **Vite + React + TypeScript + Tailwind 4**, built with pnpm and served by the Go binary from a static directory (`WEB_DIR`, `/srv/web` in the image). The app owns `/`: every GET or HEAD navigation outside `/api` and the routes registered on the mux gets `index.html`, so deep links survive a reload. Missing files with an extension are 404, never HTML; `/api/*` that no operation owns answers a JSON problem.

- **Types from the existing contract.** Core already writes `api/openapi.json` and `api/schema.d.ts` (pinned `openapi-typescript@7.13.0`) and checks both for drift. The app reads them with **openapi-fetch 0.17.0** (MIT, one direct dependency): typed paths, parameters and bodies with no generated request functions. Hey API and Orval generate SDKs, hooks or mocks; here they would add a second generator and more generated code to review.
- **Server state: TanStack Query.** Abort signals reach fetch, non-2xx answers throw status-bearing errors instead of being cached as data, 4xx is not retried, and private queries are keyed under the account so sign-out drops them. No persistent cache.
- **Routing: declarative React Router**, as in the hand-built reference app. TanStack Router types links and search params; revisit when forms and filters link across many screens.
- **Static directory, not `embed.FS`.** Core compiles `cmd/server` to generate the types Vite needs, so embedding the build would make asset presence a Go compile-time requirement. A configured `WEB_DIR` without `index.html` stops startup. Files are read through `os.Root`, so a symlink cannot escape the directory. One image, not one file.
- **Image.** A pinned Node stage (`node:24.21.0-alpine3.24`, pnpm through corepack and `packageManager`) installs from the frozen lockfile and builds next to `api/schema.d.ts`; only `dist` reaches the distroless final stage. Base projects keep the same Dockerfile: the build-stage slot renders empty.
- **Rejected: Inertia (Gonertia v3).** Small Go graph, but a page-props contract beside Huma's, while the typed API and the AI stream are needed anyway. **Rejected: recipe only.** Cookies, deep links, asset caching and build order fail in observable ways that a gate test can catch.
- AI stays a recipe: `useChat` with `DefaultChatTransport` against `/api/agent`, pinned to the `ai` release the reducer check uses, installed only in projects with `ai`.
- Risk: the app's routes and the server's never-shell list must agree. The handler reserves only `/api`; any other server route must be registered on the mux to win over the fallback.
