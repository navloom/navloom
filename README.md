# Navloom

Navloom is an open-source, AI-powered software development platform. Our goal is to make building software accessible while giving developers control over their models, code and execution environments.

## Principles

- Open-source models first; no model provider lock-in.
- Go backend and TypeScript frontend.
- Security by default: treat generated code and model output as untrusted.
- Start simple, introduce abstractions only when justified, and make changes testable.
- GitHub is the source of truth for code, issues and architecture decisions.

## Status

First vertical slice: a local React web interface, a Go streaming API, and a configurable model adapter. Demo mode works offline. No editor, AI agent, sandbox or hosted service has been implemented yet.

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

In a separate terminal, from the repository root:

```sh
cd frontend
npm ci
npm run dev
```

Open http://127.0.0.1:5173. Demo mode is the default and deliberately returns a labelled simulated response without inference or credentials.

### Connect a model

Use an OpenAI-compatible chat completions endpoint. For example, if you already run Ollama locally with a model installed:

```sh
cd backend
NAVLOOM_MODEL_MODE=live \
NAVLOOM_MODEL_BASE_URL=http://127.0.0.1:11434/v1 \
NAVLOOM_MODEL=YOUR_INSTALLED_MODEL \
go run ./cmd/navloom
```

For a hosted open-weight model, use the provider's HTTPS API base URL ending in its version path (often `/v1`), the exact hosted model ID, and set `NAVLOOM_MODEL_API_KEY` in your shell securely (never in the frontend or committed files). Prompts are sent to the configured provider in live mode. The adapter currently requires streaming chat completions with text deltas and a `[DONE]` event.

Do not expose either development server publicly. They are designed for local use without authentication.

Run the tests from the repository root:

```sh
(cd backend && go test ./...)
(cd frontend && npm ci && npm test && npm run build)
```

The TypeScript tests use Node's built-in test runner and type stripping. The Vite build also runs strict TypeScript type-checking.

## Contributing

Open an issue to discuss significant changes before implementation. Keep pull requests focused, document decisions, and include tests for changed behavior.

See [architecture](docs/architecture.md) and [architecture decisions](docs/adr/).

## License

[Apache License 2.0](LICENSE)
