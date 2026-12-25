# Architecture

## Current scope

A single Go HTTP process and a TypeScript client boundary. The initial contract is `GET /api/health`, which returns HTTP 200 with JSON `{"status":"ok"}`. This is a liveness check, not a promise that future models or runtimes are available.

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

This is a direction, not a committed implementation design. Model protocol, UI framework, persistence, isolation mechanism, authentication and deployment are not selected yet.

## Why start here?

- **Monorepo:** API contracts, frontend behavior, tests and documentation can change atomically. Separate services can be introduced when deployment or scaling needs justify them.
- **Go HTTP handlers:** the standard library exposes HTTP semantics and concurrency directly, and handlers can be tested without binding a port.
- **TypeScript client:** the type system documents contracts, but does not validate network input at runtime. Parse unknown JSON rather than asserting its type.
- **Trust boundaries:** generated programs and model responses are untrusted. Do not execute them in the Go API process, pass them credentials, or run them on a shared host without an approved isolation design.

## Milestones

1. Establish API contract, tests, development workflow and CI.
2. Choose the UI framework, editor and model provider interface; implement a thin prompt-to-response flow.
3. Add explicit project/file operations with path validation and auditable changes.
4. Select and threat-model the isolated execution runtime before enabling commands or previews.
5. Build the iterative agent loop, bounded by time, cost and permissions.

Record significant decisions in `docs/adr/` before implementing them.
