import { linkOptions } from "@tanstack/react-router";

// Never called. `pnpm typecheck` fails if navigation stops being typed (the
// router unregistered, the route tree stale or untyped), so a wrong link
// cannot silently compile. Link, navigate and redirect share these types.
export function routeGuard() {
  void linkOptions({ to: "/workspaces/$workspace", params: { workspace: "w" } });
  // @ts-expect-error no file in src/routes serves this path
  void linkOptions({ to: "/does-not-exist" });
  // @ts-expect-error the workspace path parameter is required
  void linkOptions({ to: "/workspaces/$workspace", params: {} });
  // @ts-expect-error path parameters are strings
  void linkOptions({ to: "/workspaces/$workspace", params: { workspace: 1 } });
}
