const endpoint = "https://api.anthropic.com/v1/messages/batches";

function batchId(id) {
  if (typeof id !== "string" || !/^msgbatch_[A-Za-z0-9_-]+$/.test(id)) {
    throw new Error("Invalid Anthropic batch ID");
  }
  return id;
}

function requestIds(ids) {
  const unique = new Set(ids);
  if (!unique.size || unique.size !== ids.length || unique.size > 100_000 ||
      ids.some(id => typeof id !== "string" || !/^[A-Za-z0-9_-]{1,64}$/.test(id))) {
    throw new Error("Invalid or duplicate Anthropic request IDs");
  }
  return unique;
}

function parse(text) {
  try {
    return JSON.parse(text);
  } catch {
    // JSON.parse diagnostics can include excerpts of private model output.
    throw new Error("Invalid Anthropic batch JSON");
  }
}

async function request(path, body) {
  const key = process.env.ANTHROPIC_API_KEY;
  if (!key) throw new Error("Missing ANTHROPIC_API_KEY");
  let response;
  try {
    response = await fetch(endpoint + path, {
      method: body ? "POST" : "GET",
      body,
      redirect: "error",
      signal: AbortSignal.timeout(120_000),
      headers: {
        "anthropic-version": "2026-10-21",
        "content-type": "application/json",
        authorization: `Bearer ${key}`,
      },
    });
    if (response.ok) return await response.text();
    await response.body?.cancel();
  } catch {
    throw new Error("Anthropic batch transport failed");
  }
  throw new Error(`Anthropic batch HTTP ${response.status}`);
}

export async function submit(requests) {
  requestIds(requests.map(r => r.custom_id));
  // A lost response can still mean a billable batch was created. Never retry POST.
  const batch = parse(await request("", JSON.stringify({ requests })));
  return batchId(batch?.id);
}

export async function collect(id, expectedIds) {
  const remaining = requestIds(expectedIds);
  const path = "/" + batchId(id);
  const batch = parse(await request(path));
  if (batch?.id !== id) throw new Error("Mismatched Anthropic batch ID");
  if (["in_progress", "canceling"].includes(batch.processing_status)) return null;
  if (batch.processing_status !== "ended") throw new Error("Unknown Anthropic batch status");

  // Construct the results URL ourselves so the API key stays on the fixed origin.
  const results = new Map();
  let input = 0, output = 0;
  const lines = await request(path + "/results");
  for (const line of lines.split("\n")) {
    if (!line.trim()) continue;
    const { custom_id, result } = parse(line) ?? {};
    if (!remaining.delete(custom_id)) throw new Error("Unexpected or duplicate batch result");
    const message = result?.message;
    if (result?.type !== "succeeded" || message?.stop_reason !== "end_turn" ||
        !Array.isArray(message.content)) {
      throw new Error("Failed or incomplete Anthropic batch result for " + custom_id);
    }
    if (Number.isSafeInteger(message.usage?.input_tokens)) input += message.usage.input_tokens;
    if (Number.isSafeInteger(message.usage?.output_tokens)) output += message.usage.output_tokens;
    const blocks = message.content.filter(block => block?.type === "text");
    if (blocks.some(block => typeof block.text !== "string")) throw new Error("Invalid batch text");
    const text = blocks.map(block => block.text).join("");
    if (!text.trim()) throw new Error("Empty batch result");
    results.set(custom_id, text);
  }
  if (remaining.size) throw new Error("Missing Anthropic batch results");
  if (input || output) console.log(`Batch tokens: ${input} input, ${output} output`);
  return results;
}
