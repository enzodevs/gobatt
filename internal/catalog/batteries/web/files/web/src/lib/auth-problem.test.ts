import assert from "node:assert/strict";
import { test } from "node:test";
import { authProblem } from "./auth-problem.ts";

test("the address never writes its own words on the page", () => {
  assert.equal(authProblem(""), undefined);
  assert.match(authProblem("?auth_error=auth.account_exists") ?? "", /already exists/);
  for (const code of ["", "call +1 555", "constructor"]) assert.equal(authProblem(`?auth_error=${encodeURIComponent(code)}`), "That did not work. Try again.");
});
