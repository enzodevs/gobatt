import type { ErrorCode } from "./error-code.ts";

const words: Partial<Record<ErrorCode | string, string>> = {
  "auth.account_exists":
    "An account with this address already exists. Sign in to it the way you did before, then connect this provider under Sign-in and security.",
  "auth.identity_taken": "That account already opens another account here.",
  "auth.wrong_identity": "That is not the account connected here. Choose the right one.",
  "auth.oidc_registration_closed": "There is no account for you here yet. Ask for an invitation.",
};

/** Why coming back from Google, Apple or GitHub did not work, or undefined. The API puts the code in the address: pass window.location.search. */
export function authProblem(search: string): string | undefined {
  const code = new URLSearchParams(search).get("auth_error");
  if (code === null) return undefined;
  // The code comes from the address bar: show our words, never its text.
  return Object.hasOwn(words, code) ? words[code] : "That did not work. Try again.";
}
