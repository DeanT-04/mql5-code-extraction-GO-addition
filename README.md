# mql5-code-extraction-GO-addition

Minimal, secure, dependency-free Go tool that extracts `#property` and `#include` directives from MQL5 source files (indicators, EAs, scripts). Zero third-party dependencies — standard library only.

## Quick start

```bash
./bash/setup.sh        # once: install golangci-lint + goimports (optional but recommended)
./bash/dev.sh          # full dev loop: format + vet + lint + race tests + build
./bash/git-push.sh     # stage → checks → commit → push (auto message; use -m "msg" for your own)
go run ./cmd/extract path/to/indicator.mq5
```

`extract` prints tab-separated records, one per directive:

```
property	indicator_buffers	4
property	indicator_color1	clrDodgerBlue
include	system	Trade/Trade.mqh
include	local	MyHeader.mqh
```

## Requirements

- Go 1.26+ (latest stable)
- bash (Git Bash on Windows, or any POSIX shell)

## Layout

```
.
├── bash/                  # dev scripts (dev.sh = checks, git-push.sh = git pipeline, setup.sh = toolchain)
├── cmd/
│   └── extract/           # CLI entry point (flags, exit codes, stdout/stderr)
├── internal/
│   └── extract/           # pure parsing logic, no external deps
├── .golangci.yml          # lint config (gosec + standard linters)
├── .gitignore
└── AGENTS.md              # project conventions loaded into agent sessions
```

## Testing

```bash
go test -race -cover ./...
```

All exported functions in `internal/extract` have table-driven tests, including edge cases (CRLF input, comments, case-insensitivity, oversized lines).
