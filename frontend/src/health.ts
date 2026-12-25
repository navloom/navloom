export type Health = { status: "ok" };

/** Validate an untrusted response at the API boundary. */
export function parseHealth(value: unknown): Health {
  if (
    typeof value !== "object" ||
    value === null ||
    !("status" in value) ||
    value.status !== "ok"
  ) {
    throw new Error("Invalid health response");
  }
  return { status: "ok" };
}

export async function fetchHealth(fetcher: typeof fetch = fetch): Promise<Health> {
  const response = await fetcher("/api/health");
  if (!response.ok) {
    throw new Error(`Health request failed: ${response.status}`);
  }
  return parseHealth(await response.json());
}
