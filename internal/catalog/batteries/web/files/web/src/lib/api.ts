import createClient from "openapi-fetch";
import type { components, paths } from "../../../api/schema";

// Types come from the server's contract (scripts/gen.sh writes api/schema.d.ts):
// a renamed field or path fails `pnpm typecheck`, not the deployed page.
export type Schemas = components["schemas"];
export type Workspace = Schemas["Workspace"];
export type Member = Schemas["MemberInfo"];

// Same origin: Vite proxies /api in development, the Go server serves both in production.
export const api = createClient<paths>({ baseUrl: "", credentials: "same-origin" });

export { type ErrorCode, isCode } from "./error-code";
export { ApiError, isStatus, unwrap } from "./problem";
