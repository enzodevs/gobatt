import assert from "node:assert/strict";
import { test } from "node:test";
import { emailProblem, passwordProblem } from "./account-input.ts";

test("password length follows the server: characters at least, bytes at most", () => {
  assert.equal(passwordProblem("twelve chars"), undefined);
  assert.ok(passwordProblem("eleven char"));
  assert.ok(passwordProblem("🙂".repeat(6)), "six emoji are six characters, not twelve");
  assert.equal(passwordProblem("a".repeat(1024)), undefined);
  assert.ok(passwordProblem("é".repeat(513)), "1026 bytes");
});

test("an email needs a name and a domain", () => {
  assert.equal(emailProblem("ana+b@example.com"), undefined);
  for (const bad of ["", "ana", "@example.com", "ana@", "a na@example.com"]) assert.ok(emailProblem(bad), bad);
});
