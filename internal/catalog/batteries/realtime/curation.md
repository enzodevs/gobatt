# Curation review, 2026-11-30; broadcaster 2026-12-10

Recipe-only until 0.4. A change committed on one instance never reached listeners on another, and the fix (a dedicated LISTEN connection that reconnects and recovers what it missed) is hard to get right and the same in every product, so it ships as tested code. The stream itself stays a recipe: what it sends and who may read it is the product's.


## 7. Realtime — ADOPT · streaming battery

**Stdlib is enough** for one-way events: `net/http`, `text/event-stream` and explicit flushing. Respect disconnects, proxy buffering and slow clients; only promise resume if event IDs can be replayed. For duplex sessions adopt **coder/websocket** instead.
- **Evidence:** [Go stdlib 1.27.4](https://go.dev/doc/devel/release#go1.27.4) (2026-11-10; toolchain). [BSD-3-Clause; 139,960 stars; last commit 2026-11-27](https://github.com/golang/go); [issues 9,198 open / ≥64 closed](https://github.com/golang/go/issues). OSV 0; [Scorecard 6.2](https://api.securityscorecards.dev/projects/github.com/golang/go).
- **Evidence:** [`github.com/coder/websocket` v1.8.15](https://proxy.golang.org/github.com/coder/websocket/@v/v1.8.15.info) (2026-06-15; Go ≥1.23). [ISC; 5,595 stars; last commit 2026-11-19](https://github.com/coder/websocket); [issues 58 open / 1 closed](https://github.com/coder/websocket/issues). OSV 0; [Scorecard unavailable](https://api.securityscorecards.dev/projects/github.com/coder/websocket).
- [gorilla/websocket](https://github.com/gorilla/websocket): viable for an existing Gorilla implementation, but coder's context-based reads/writes fit new handlers. WebSockets alone are not a broadcast bus across replicas.
