import assert from "node:assert/strict";
import { test } from "node:test";
import { explain } from "./explain.ts";
import { ApiError } from "./problem.ts";

test("a failed request is explained by its cause", () => {
  assert.match(explain(new ApiError(429, "too many requests")), /^Too many attempts/);
  assert.match(explain(new TypeError("Failed to fetch")), /connection/);
  assert.equal(explain(new ApiError(403, "only owners")), "only owners");
});

test("server internals never reach the page", () => {
  assert.doesNotMatch(explain(new ApiError(502, "pq: dial tcp")), /pq/);
  assert.doesNotMatch(explain(new Error("cannot read x")), /cannot read/);
});
