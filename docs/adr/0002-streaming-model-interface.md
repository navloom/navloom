# ADR 0002: React client and streaming model boundary

**Status:** Accepted

## Decision

Use React with Vite for the client and Go's standard HTTP library for the backend. Define a small provider interface that streams text deltas via a callback and accepts a Go context for cancellation. Start with an offline mock and an OpenAI-compatible SSE adapter configured at server startup. The browser receives NDJSON instead of the upstream wire format.

## Rationale

HTTP transports bytes rather than application messages. SSE defines framing for upstream events; NDJSON gives our browser a simple, typed, provider-neutral event protocol. Incremental UTF-8 decoding and buffering are necessary because network reads can split records or characters. Go request contexts propagate cancellation, so a stopped browser request can terminate upstream work.

React separates rendering from the network client. Vite's development proxy avoids opening cross-origin API access.

## Security and limitations

The development API binds to loopback, checks Host and Origin, rejects non-JSON prompts, caps prompt and output size and concurrent inference, uses a deadline, disallows provider redirects and requires HTTPS for non-loopback model URLs. Keys stay server-side. Model errors are sanitized. Model output renders as text, never as HTML or commands. This is not an authentication or billing system: do not expose it publicly. Live mode intentionally sends prompt data to the configured endpoint. The specific model and provider remain deployment choices; no hosted model has been provisioned.
