// Run by TestFakeStream in the gate on bytes emitted by the real Go handler.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { readUIMessageStream } from "ai";

const { wire, stored } = JSON.parse(readFileSync(0, "utf8"));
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
for await (const message of readUIMessageStream({
  stream,
  terminateOnError: true,
}))
  final = message;
assert.deepEqual(JSON.parse(JSON.stringify(final)), stored);
