# AGENTS.md — mql5-code-extraction-GO-addition

Go CLI that extracts `#property` / `#include` metadata from MQL5 source files. Minimal, secure, dependency-free (stdlib only), latest Go only. Every change must keep the full dev loop green.

## Commands

- `./bash/dev.sh` — THE dev loop: gofmt + goimports → `go vet` → golangci-lint → `go test -race -cover` → `go build` → `go mod tidy` check. Run it after any change.
- `./bash/dev.sh --strict` — same, but fails if golangci-lint/goimports are missing (CI mode).
- `./bash/git-push.sh` — full git pipeline: stage → dev checks → commit → push. Auto-generates a conventional-commit message; use `-m "msg"` to write your own, `-n` for a dry run, `--no-checks` to skip the gate.
- `./bash/setup.sh` — one-time install of golangci-lint v2 + goimports into `~/go/bin`.
- `go test -race -cover ./...` — tests only.
- `go run ./cmd/extract <file.mq5>` — run the CLI (prints `property\t<key>\t<value>` and `include\t<system|local>\t<path>`).

## Architecture

- `cmd/extract/` — CLI entry point. All logic in `run()` (testable); main is a 3-line wrapper. Exit codes: 0 ok, 1 runtime error, 2 usage error.
- `internal/extract/` — pure parsing: `Properties(src)` and `Includes(src)`. No external deps, no I/O.
- `bash/` — `dev.sh` (pipeline), `setup.sh` (toolchain install). Bash only, POSIX + Git Bash.
- `.golangci.yml` — golangci-lint v2 config: `linters.default: standard` + `gosec`; `formatters: gofmt, goimports`.
- `.gitattributes` — forces LF for `*.sh` (critical on Windows).

## Conventions

- **Formatting**: gofmt + goimports via `./bash/dev.sh`; never commit unformatted code.
- **Errors**: wrap with context (`fmt.Errorf("...: %w", err)`), never ignore; CLI reports to stderr, data to stdout.
- **Tests**: table-driven; every exported function covered, including edge cases (CRLF, comments, case-insensitivity, oversized input). `go test -race` must stay clean — note `-race` needs `CGO_ENABLED=1` (a C toolchain); `./bash/dev.sh` auto-falls back to plain `go test` when cgo is unavailable (this dev machine has none).
- **Security**: bounded parsing (bufio.Scanner caps — see `maxLineBytes`); no unbounded reads; no third-party deps unless justified; gosec clean.
- **Modernity**: LATEST Go only (go.mod: 1.26). No deprecated/outdated APIs, patterns, or tool versions.
- **Git**: finish work by running `./bash/git-push.sh` (or `-m "message"`) and ALWAYS verify the push landed: `git status -sb` should read `## main...origin/main` (nothing ahead/behind) — optionally `git ls-remote origin`. Never leave completed work only local: the user checks GitHub and expects it live. Keep `main` as the only branch; no force-push to `origin/main`; conventional-commit messages.

## Notes

-
