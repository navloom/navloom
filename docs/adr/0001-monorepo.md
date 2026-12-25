# ADR 0001: Use a Go and TypeScript monorepo

**Status:** Accepted

## Context

Navloom is in early development. Frontend and backend contracts will evolve together, and the project values simplicity, testability and open-source contributors.

## Decision

Use one public GitHub repository with separate Go backend and TypeScript frontend directories. Keep changes small, documented and tested. Begin with a modular Go process rather than separate network services. Use Apache 2.0 for the repository.

## Consequences

Cross-stack changes can be reviewed together. CI can validate both sides of the API contract. The repository is not bound to a particular frontend framework, model host, sandbox technology or deployment provider; each requires a later decision.

## Alternatives

Separate repositories increase version coordination and cross-repository review overhead. A multi-service architecture adds deployment and distributed-system complexity before we know the boundaries.
