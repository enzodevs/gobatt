import type { components } from "../../../api/schema.d.ts";
import { ApiError } from "./problem.ts";

/** Every reason the API gives for an error, from the contract. Match on it, never on the message. */
export type ErrorCode = components["schemas"]["ErrorModel"]["code"];

/** Whether the API refused for one of these reasons; a wrong code fails `pnpm typecheck`. */
export const isCode = (error: unknown, ...codes: ErrorCode[]) =>
  error instanceof ApiError && "code" in error && codes.some((code) => code === error.code);
