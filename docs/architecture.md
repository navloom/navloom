# Architecture

## Current scope

A single Go HTTP process and a React + Vite TypeScript client. `GET /api/health` is a liveness check, not a model availability guarantee. `GET /api/model` exposes the configured model mode and name (never its credentials). `POST /api/chat` streams one prompt response as newline-delimited JSON (NDJSON).

Each line is a JSON event: `{"type":"delta","text":"..."}`, `{"type":"done"}`, or `{"type":"error","text":"..."}`. Errors before streaming use ordinary HTTP status codes. An error or missing terminal event means the response is incomplete. Cancelling the browser request propagates through Go's request context to model inference.

Go translates provider SSE frames into our own events. That keeps the frontend independent of a provider's wire protocol. No conversation data is persisted and no generated output is executed.

## Proposed evolution

```text
Browser (TypeScript)
        |
        | HTTP API / streamed events
        v
Go control plane
        |                   |
        v                   v
Model provider adapter   Workspace runtime boundary
        |                   |
        v                   v
Open-weight inference    Isolated execution and previews
```

This is a direction, not a committed implementation design. React + Vite and a configurable OpenAI-compatible model adapter are selected for this slice. Concrete hosted model, persistence, isolation mechanism, authentication and deployment are not selected yet.

## Why start here?

- **Monorepo:** API contracts, frontend behavior, tests and documentation can change atomically. Separate services can be introduced when deployment or scaling needs justify them.
- **Go HTTP handlers:** the standard library exposes HTTP semantics and concurrency directly, and handlers can be tested without binding a port.
- **TypeScript client:** the type system documents contracts, but does not validate network input at runtime. Parse unknown JSON rather than asserting its type.
- **Trust boundaries:** generated programs and model responses are untrusted. Do not execute them in the Go API process, pass them credentials, or run them on a shared host without an approved isolation design.

## Milestones

1. Establish API contract, tests, development workflow and CI.
2. Implement a thin prompt-to-response flow with React + Vite and a model adapter; choose an editor separately.
3. Add explicit project/file operations with path validation and auditable changes.
4. Select and threat-model the isolated execution runtime before enabling commands or previews.
5. Build the iterative agent loop, bounded by time, cost and permissions.

Record significant decisions in `docs/adr/` before implementing them.
