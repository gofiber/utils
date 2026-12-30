# AGENTS.md

Guidance for AI coding agents working in this repository.

## What this repository is

gofiber/utils exports fast, low-allocation helpers for [Fiber](https://github.com/gofiber/fiber), its middleware and user code. The callers live in those other modules, so most exported functions have none here.

## Reviewing and proposing API changes

- If grep finds no non-test usage of a public function or package here, that is expected. Do not suggest moving it to `internal/`.
- Judge a new exported API by its contract (documented preconditions, aliasing rules, edge cases), its tests (including property or fuzz tests for bit-twiddling code), names that match the existing API, and benchmark evidence for performance claims.
- Every exported function is a long-term maintenance commitment. Point out sharp-edged contracts (unchecked preconditions, approximate results, unsafe memory semantics), so that maintainers approve them knowingly.

## Conventions

- Verify performance claims with benchstat (base vs. head on the same machine, at least `-count=10`), never with single runs. Compare several builds with `-ldflags=-randlayout=N`, because where the linker places a function can change its speed by up to 50%.
- `make test` runs the suite with the race detector and shuffle, `make lint` runs golangci-lint, and `make format` applies gofumpt.
- README.md is a function catalog with benchmark blocks. New exported functions need a short README section.
- Each benchmark block starts with the `go test` command that produced it. `make benchupdate` re-runs it and refreshes the rows it reports, and `make benchfmt` aligns the tables. Regenerate the numbers for the code you touched in the same run. On a pull request, a maintainer can do that by commenting `/bench-readme` (arm64) or `/bench-readme-amd64`.
- Write code, comments, commit messages, and PR text in English.
