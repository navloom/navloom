import assert from "node:assert/strict";
import test from "node:test";
import { fetchHealth, parseHealth } from "./health.ts";

test("accepts the documented health response", () => {
  assert.deepEqual(parseHealth({ status: "ok" }), { status: "ok" });
});

test("rejects malformed responses", () => {
  for (const value of [null, [], "ok", {}, { status: "error" }]) {
    assert.throws(() => parseHealth(value), /Invalid health response/);
  }
});

test("fetches the health endpoint", async () => {
  const fakeFetch: typeof fetch = async (input) => {
    assert.equal(input, "/api/health");
    return Response.json({ status: "ok" });
  };
  assert.deepEqual(await fetchHealth(fakeFetch), { status: "ok" });
});

test("rejects unsuccessful HTTP responses", async () => {
  const fakeFetch: typeof fetch = async () => new Response(null, { status: 503 });
  await assert.rejects(fetchHealth(fakeFetch), /Health request failed: 503/);
});
