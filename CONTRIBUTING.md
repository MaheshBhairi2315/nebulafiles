# Contributing to NebulaFiles

Thanks for your interest! NebulaFiles is an early-stage, community-driven project.

## Getting started
1. Read [`docs/architecture/ARCHITECTURE.md`](docs/architecture/ARCHITECTURE.md).
2. Browse [open issues](https://github.com/MaheshBhairi2315/nebula-files/issues); look for `good first issue` and `help wanted`.
3. Comment on an issue to claim it before starting work.

## Development workflow
- Fork, branch from `main` using `feat/<area>-<slug>` or `fix/<area>-<slug>`.
- Run `make lint test` before pushing.
- Keep PRs focused; reference the issue (`Closes #123`).
- Conventional Commits are required (`feat:`, `fix:`, `docs:`, `chore:`, ...).

## Code standards
- Go: `gofmt`, `golangci-lint`, table-driven tests.
- TypeScript: `eslint`, `prettier`, React Testing Library.
- All new endpoints update the OpenAPI spec; all new metrics are documented.

## Review
Two maintainer approvals for protocol/storage changes, one for docs/UI. CI must be green.
