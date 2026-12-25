import assert from "node:assert/strict";
import test from "node:test";
import { readChatStream } from "./chat.ts";

function stream(text: string, chunkSize = 3): ReadableStream<Uint8Array> {
  const bytes = new TextEncoder().encode(text);
  return new ReadableStream({
    start(controller) {
      for (let i = 0; i < bytes.length; i += chunkSize) {
        controller.enqueue(bytes.slice(i, i + chunkSize));
      }
      controller.close();
    },
  });
}

test("reassembles NDJSON and multibyte text across network chunks", async () => {
  let output = "";
  await readChatStream(stream('{"type":"delta","text":"Hello "}\n{"type":"delta","text":"世界"}\n{"type":"done"}\n', 1), (delta) => { output += delta; });
  assert.equal(output, "Hello 世界");
});

test("surfaces a model error after receiving partial output", async () => {
  let output = "";
  await assert.rejects(
    readChatStream(stream('{"type":"delta","text":"partial"}\n{"type":"error","text":"Model failed"}\n'), (delta) => { output += delta; }),
    /Model failed/,
  );
  assert.equal(output, "partial");
});

test("rejects a truncated stream and invalid records", async () => {
  await assert.rejects(readChatStream(stream('{"type":"delta","text":"partial"}\n'), () => {}), /ended before completion/);
  await assert.rejects(readChatStream(stream('{"type":"delta","text":12}\n'), () => {}), /Invalid model event/);
});

test("rejects data after completion", async () => {
  await assert.rejects(readChatStream(stream('{"type":"done"}\n{"type":"delta","text":"late"}\n'), () => {}), /after completion/);
});
