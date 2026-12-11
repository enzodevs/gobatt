import { ApiError } from "./problem.ts";

/** What a failed request means to the person reading it: the cause, then what to do. */
export function explain(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 429) return "Too many attempts. Wait a few minutes, then try again.";
    if (error.status >= 500) return "The server could not answer. Try again in a moment.";
    return error.message;
  }
  // fetch rejects with a TypeError when no answer arrived.
  if (error instanceof TypeError) return "Could not reach the server. Check your connection, then try again.";
  return "Something unexpected happened. Try again.";
}
