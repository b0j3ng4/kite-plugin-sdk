# Contributing to kite-plugin-sdk

Thank you for considering contributing. This document outlines how to get started and what we expect.

## Development setup

1. Clone the repository and ensure Go 1.21+ is installed.
2. Install tooling used by pre-commit and CI:
   - [pre-commit](https://pre-commit.com/) — `pip install pre-commit` or `brew install pre-commit`
   - [gofumpt](https://github.com/mvdan/gofumpt) — `go install mvdan.cc/gofumpt@latest`
   - [golangci-lint](https://golangci-lint.run/) — see project [install](https://golangci-lint.run/usage/install/)
3. Install pre-commit hooks: `pre-commit install`
4. Run tests: `make test`

## Code standards

- Follow Go conventions: `gofmt`/`gofumpt`, `go vet`, and `golangci-lint` must pass.
- Use `context.Context` for long-running or cancellable operations where applicable.
- Handle errors explicitly; avoid `panic` in library code.
- Add or update tests for new or changed behavior.
- Keep the package small and cohesive; avoid unnecessary dependencies.

## Commit messages

We use [Conventional Commits](https://www.conventionalcommits.org/). Commit messages are linted in CI with commitlint. Example:

- `feat: add X`
- `fix: correct Y`
- `docs: update README`
- `test: add tests for Z`

Pre-commit and the "Lint commit messages" workflow will check commit message format on PRs.

## Pull requests

1. Branch from `main`, make changes, and ensure `make test` and `make lint` pass.
2. Run `pre-commit run --all-files` before pushing.
3. Open a PR with a clear description and reference any related issues.
4. Keep the PR focused; separate refactors from feature changes when possible.

## Questions

Open a [GitHub Discussion](https://github.com/b0j3ng4/kite-plugin-sdk/discussions) or an issue if something is unclear.
