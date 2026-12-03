import { api } from "./api";

// Never called. `pnpm typecheck` fails if the generated client stops rejecting
// calls the contract does not allow, so the types cannot silently become `any`.
export function contractGuard() {
  // @ts-expect-error not an operation in api/openapi.json
  void api.GET("/api/does-not-exist");
  // @ts-expect-error the workspace path parameter is required
  void api.GET("/api/workspaces/{workspace}", { params: { path: {} } });
}
