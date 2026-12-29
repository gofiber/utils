# AGENTS.md

Guidance for AI coding agents working in this repository.

## What this repository is

gofiber/utils is a helper library for [Fiber](https://github.com/gofiber/fiber) and its middleware ecosystem. It exports fast, low-allocation helpers; the consumers live in other modules (fiber itself, middleware, user code).

## Reviewing and proposing API changes

- Expect exported functions to have no callers in this module, because the repository exists to export helpers for downstream modules. If grep finds no non-test usage here, that is no reason to move a new public function or package to `internal/`.
- Judge a new exported API by the clarity of its contract (documented preconditions, aliasing rules, edge cases), its test coverage (including property or fuzz tests for bit-twiddling code), names that match the existing API, and benchmark evidence for performance claims.
- Adding API does not break SemVer, but it is a long-term maintenance commitment. Point out sharp-edged contracts (unchecked preconditions, approximate results, unsafe memory semantics), so that maintainers approve them knowingly.

## Conventions

- Verify performance claims with benchstat (base vs. head on the same machine, at least `-count=10`), never with single runs.
- `make test` runs the suite with race detector and shuffle; `make lint` runs golangci-lint; `make format` applies gofumpt; `make benchfmt` aligns the benchmark tables in README.md and `make benchupdate` re-measures them.
- README.md is a function catalog with benchmark blocks. New exported functions need a README section, and benchmark numbers for touched paths should be regenerated in the same run.
- Each benchmark block starts with the `go test` command that produced it; `make benchupdate` re-runs that command and refreshes the values of the rows it reports, leaving rows it does not measure alone. A maintainer can trigger the same thing on a pull request by commenting `/bench-readme` (arm64) or `/bench-readme-amd64`.
- Write code, comments, commit messages, and PR text in English.
