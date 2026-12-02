// Run by TestAgentStream in the gate on bytes emitted by the real Go handler.
// Without `stored` it prints the reduced message for the Go test to inspect.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { readUIMessageStream } from "ai";

const { wire, stored, expectedError } = JSON.parse(readFileSync(0, "utf8"));
const frames = wire
  .trimEnd()
  .split("\n\n")
  .map((line) => {
    assert.ok(line.startsWith("data: "));
    return line.slice(6);
  });
assert.equal(frames.pop(), "[DONE]");
const stream = new ReadableStream({
  start(controller) {
    for (const frame of frames) controller.enqueue(JSON.parse(frame));
    controller.close();
  },
});
let final;
const errors = [];
for await (const message of readUIMessageStream({
  stream,
  terminateOnError: expectedError === undefined,
  onError(error) { errors.push(error.message); },
}))
  final = message;
assert.deepEqual(errors, expectedError ? [expectedError] : []);
if (stored === undefined) process.stdout.write(JSON.stringify(final));
else assert.deepEqual(JSON.parse(JSON.stringify(final)), stored);
