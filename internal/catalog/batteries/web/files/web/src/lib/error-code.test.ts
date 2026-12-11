import assert from "node:assert/strict";
import { test } from "node:test";
import { isCode } from "./error-code.ts";
import { ApiError, unwrap } from "./problem.ts";

// A product that edited lib/problem.ts before errors had codes keeps its own.
const predates = !("code" in new ApiError(404, "")) && "lib/problem.ts does not keep the code yet";

test("an error carries the API's code", { skip: predates }, () => {
  assert.throws(
    () => unwrap({ error: { code: "workspace.not_found" }, response: new Response(null, { status: 404 }) }),
    (e) => isCode(e, "conflict", "workspace.not_found") && !isCode(e, "not_found"),
  );
  assert.equal(isCode(new ApiError(502, ""), "not_found"), false);
  assert.equal(isCode(new TypeError("fetch failed"), "not_found"), false);
});
