import assert from "node:assert/strict";
import { test } from "node:test";
import { ApiError, isCode, isStatus, shouldRetry, unwrap } from "./problem.ts";

const answer = (status: number, statusText = "") => new Response(null, { status, statusText });

test("unwrap returns 2xx data and throws the problem detail otherwise", () => {
  assert.deepEqual(unwrap({ data: { id: 1 }, response: answer(200) }), { id: 1 });
  assert.throws(
    () => unwrap({ error: { status: 403, detail: "only owners" }, response: answer(403, "Forbidden") }),
    (e) => isStatus(e, 403) && (e as ApiError).message === "only owners",
  );
  assert.throws(
    () => unwrap({ error: { code: "workspace.not_found" }, response: answer(404) }),
    (e) => isCode(e, "conflict", "workspace.not_found") && !isCode(e, "not_found"),
  );
  assert.throws(() => unwrap({ error: "", response: answer(502) }), (e) => isStatus(e, 502) && (e as Error).message === "HTTP 502");
});

test("4xx is never retried; one retry for network errors and 5xx", () => {
  assert.equal(shouldRetry(0, new ApiError(401, "")), false);
  assert.equal(shouldRetry(0, new ApiError(503, "")), true);
  assert.equal(shouldRetry(0, new TypeError("fetch failed")), true);
  assert.equal(shouldRetry(1, new ApiError(503, "")), false);
});
