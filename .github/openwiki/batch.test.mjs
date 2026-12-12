import assert from "node:assert/strict";
import test from "node:test";
import { collect, submit } from "./batch.mjs";

const endpoint = "https://api.anthropic.com/v1/messages/batches";
const id = "msgbatch_01HkcTjaV5uDC8jWR4ZsDV8d";
const requests = [{ custom_id: "page-1", params: { model: "claude-opus-5-5" } }];
const ended = { id, processing_status: "ended", results_url: "https://example.invalid" };

function stub(t, ...responses) {
  t.mock.property(process, "env", { ANTHROPIC_API_KEY: "test-key" });
  return t.mock.method(globalThis, "fetch", async () => {
    const next = responses.shift();
    if (next instanceof Error) throw next;
    if (next instanceof Response) return next;
    return typeof next === "string" ? new Response(next) : Response.json(next);
  }).mock;
}

function row(custom_id, stop_reason = "end_turn") {
  const content = [
    { type: "thinking", thinking: "private" },
    { type: "text", text: custom_id },
    { type: "text", text: "!" },
  ];
  return JSON.stringify({ custom_id, result: { type: "succeeded", message: { content, stop_reason } } });
}

test("submits once and polls pending status without fetching results", async t => {
  const mock = stub(t, { id }, { id, processing_status: "in_progress" });
  assert.equal(await submit(requests), id);
  assert.equal(await collect(id, ["page-1"]), null);
  assert.equal(mock.callCount(), 2);
  const [url, init] = mock.calls[0].arguments;
  assert.equal(url, endpoint);
  assert.equal(init.method, "POST");
  assert.equal(init.redirect, "error");
  assert.equal(init.headers.authorization, "Bearer test-key");
  assert.deepEqual(JSON.parse(init.body), { requests });
});

test("matches reversed JSONL by ID, concatenating text only on the fixed origin", async t => {
  const mock = stub(t, ended, row("b") + "\r\n" + row("a") + "\n");
  assert.deepEqual(await collect(id, ["a", "b"]), new Map([["a", "a!"], ["b", "b!"]]));
  assert.deepEqual(mock.calls.map(c => c.arguments[0]), [endpoint + "/" + id, endpoint + "/" + id + "/results"]);
});

test("rejects malformed or duplicate IDs before any request", async t => {
  const mock = stub(t);
  await assert.rejects(collect("../results", ["a"]), /batch ID/);
  await assert.rejects(collect(id, ["a", "a"]), /request IDs/);
  await assert.rejects(submit([...requests, ...requests]), /request IDs/);
  assert.equal(mock.callCount(), 0);
});

test("fails the whole batch on missing, duplicate, unknown, failed or truncated results", async t => {
  const invalid = [
    "", row("b"), row("other"), row("a", "max_tokens"), row("a", "refusal"),
    ...["errored", "expired", "canceled"].map(type => JSON.stringify({ custom_id: "a", result: { type } })),
  ];
  const mock = stub(t, ...invalid.flatMap(line => [ended, row("b") + "\n" + line]));
  for (const _ of invalid) await assert.rejects(collect(id, ["a", "b"]), /batch result/);
  assert.equal(mock.callCount(), invalid.length * 2);
});

test("transport, HTTP and parser errors omit sensitive data and never retry POST", async t => {
  const mock = stub(t, new Error("private"), new Response("private", { status: 429 }), "private");
  await assert.rejects(submit(requests), { message: "Anthropic batch transport failed" });
  await assert.rejects(submit(requests), { message: "Anthropic batch HTTP 429" });
  await assert.rejects(submit(requests), { message: "Invalid Anthropic batch JSON" });
  assert.equal(mock.callCount(), 3);
});
