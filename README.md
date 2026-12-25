# Navloom

Navloom is an open-source, AI-powered software development platform. Our goal is to make building software accessible while giving developers control over their models, code, and execution environments.

## Principles

- Open-source models first; no model provider lock-in.
- Go backend and TypeScript frontend.
- Security by default: treat generated code and model output as untrusted.
- Start simple, introduce abstractions only when justified, and make changes testable.
- GitHub is the source of truth for code, issues, and architecture decisions.

## Status

Early development. The first milestone is a small vertical slice demonstrating an editor, a backend API, a model integration, and a safe preview workflow. Navloom does not yet execute generated code or provide a hosted service.

## Repository layout

```text
backend/    Go API and domain logic
frontend/   TypeScript web client
docs/       Architecture and engineering decisions
.github/    Automated checks
```

Architecture decisions and setup instructions will live alongside the code.

## Contributing

Open an issue to discuss significant changes before implementation. Keep pull requests focused, document decisions, and include tests for changed behavior.

## License

Apache 2.0 (license file to be added in the initial foundation).
