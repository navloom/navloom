# Navloom

Navloom is an open-source, AI-powered software development platform. Our goal is to make building software accessible while giving developers control over their models, code and execution environments.

## Principles

- Open-source models first; no model provider lock-in.
- Go backend and TypeScript frontend.
- Security by default: treat generated code and model output as untrusted.
- Start simple, introduce abstractions only when justified, and make changes testable.
- GitHub is the source of truth for code, issues and architecture decisions.

## Status

Early foundation: a Go API with a health endpoint and a tested TypeScript client contract. No editor, AI agent, sandbox or hosted service has been implemented yet.

## Repository layout

```text
backend/             Go API and domain logic
  cmd/navloom/       API process entry point
  internal/api/      HTTP handlers and tests
frontend/            TypeScript web client foundation
docs/                Architecture and engineering decisions
.github/workflows/   Automated checks
```

## Local development

Prerequisites: Go 1.24+ and Node.js 24+.

Run the API from the repository root:

```sh
cd backend
go run ./cmd/navloom
```

In a separate terminal:

```sh
curl http://127.0.0.1:8080/api/health
```

Expected JSON: `{"status":"ok"}`.

Run the tests from the repository root:

```sh
(cd backend && go test ./...)
(cd frontend && npm test)
```

The TypeScript tests use Node's built-in test runner and type stripping. Full browser bundling and static type-checking are deferred until we select a frontend toolchain.

## Contributing

Open an issue to discuss significant changes before implementation. Keep pull requests focused, document decisions, and include tests for changed behavior.

See [architecture](docs/architecture.md) and [architecture decisions](docs/adr/).

## License

[Apache License 2.0](LICENSE)
