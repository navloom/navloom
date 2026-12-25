export type ModelInfo = { mode: "mock" | "live"; name: string };

export async function getModelInfo(signal?: AbortSignal): Promise<ModelInfo> {
  const response = await fetch("/api/model", { signal });
  if (!response.ok) throw new Error("Model unavailable");
  const value: unknown = await response.json();
  if (
    typeof value !== "object" || value === null ||
    !("mode" in value) || (value.mode !== "mock" && value.mode !== "live") ||
    !("name" in value) || typeof value.name !== "string"
  ) {
    throw new Error("Invalid model response");
  }
  return { mode: value.mode, name: value.name };
}

/** Network chunks may split JSON records and even individual UTF-8 characters. */
export async function readChatStream(
  body: ReadableStream<Uint8Array>,
  onDelta: (text: string) => void,
): Promise<void> {
  const reader = body.getReader();
  const decoder = new TextDecoder("utf-8", { fatal: true });
  let buffer = "";
  let finished = false;
  function consume(line: string) {
    if (!line.trim()) return;
    if (finished) throw new Error("Unexpected event after completion");
    const value: unknown = JSON.parse(line);
    if (typeof value !== "object" || value === null || !("type" in value)) {
      throw new Error("Invalid model event");
    }
    if (value.type === "delta" && "text" in value && typeof value.text === "string") {
      onDelta(value.text);
    } else if (value.type === "error" && "text" in value && typeof value.text === "string") {
      throw new Error(value.text);
    } else if (value.type === "done") {
      finished = true;
    } else {
      throw new Error("Invalid model event");
    }
  }
  try {
    while (true) {
      const { value, done } = await reader.read();
      buffer += decoder.decode(value, { stream: !done });
      let newline: number;
      while ((newline = buffer.indexOf("\n")) >= 0) {
        consume(buffer.slice(0, newline));
        buffer = buffer.slice(newline + 1);
      }
      if (buffer.length > 512 * 1024) throw new Error("Model event exceeded limit");
      if (done) {
        if (buffer.trim()) consume(buffer);
        break;
      }
    }
    if (!finished) throw new Error("Model stream ended before completion");
  } finally {
    await reader.cancel().catch(() => undefined);
    reader.releaseLock();
  }
}

export async function streamChat(
  prompt: string,
  onDelta: (text: string) => void,
  signal: AbortSignal,
): Promise<void> {
  const res = await fetch("/api/chat", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ prompt }),
    signal,
  });
  if (!res.ok) throw new Error(`Request failed (HTTP ${res.status})`);
  if (!res.body || !res.headers.get("content-type")?.startsWith("application/x-ndjson")) {
    throw new Error("Response is not a model stream");
  }
  await readChatStream(res.body, onDelta);
}
