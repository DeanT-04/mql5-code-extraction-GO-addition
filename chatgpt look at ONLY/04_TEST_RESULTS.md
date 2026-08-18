# 04 — Test Results

All commands were run from the repository root on
`windows/amd64`, Go `1.26.5`, `CGO_ENABLED=0`.

## `go test ./...`

Command:

```
go test ./...
```

Result: **PASS**

```
ok  	github.com/DeanT-04/mql5-code-extraction-GO-addition/cmd/extract	1.873s
ok  	github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/extract	0.845s
ok  	github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/vision	(cached)
```

## `go test -cover ./...` (via `./bash/dev.sh`)

Command:

```
./bash/dev.sh
```

Result: **PASS** — all checks passed (format, vet, lint, test, build, tidy).

```
ok  	github.com/DeanT-04/mql5-code-extraction-GO-addition/cmd/extract	1.641s	coverage: 87.2% of statements
ok  	github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/extract	(cached)	coverage: 93.2% of statements
ok  	github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/vision	(cached)	coverage: 90.0% of statements
```

Test counts: `internal/vision` 30 tests, `cmd/extract` 12 tests,
`internal/extract` 7 tests.

## `go test -race ./...`

Command:

```
go test -race ./...
```

Result: **NOT RUN** (pre-existing machine limitation, not caused by this work).

```
go: -race requires cgo; enable cgo by setting CGO_ENABLED=1
```

`CGO_ENABLED=0` on this machine (no C toolchain). `./bash/dev.sh` detects this
and falls back to plain `go test -cover`, which passed.

## `go vet ./...`

Command:

```
go vet ./...
```

Result: **PASS** — no output, exit 0.

## `golangci-lint run ./...`

Command:

```
golangci-lint run ./...
```

Result: **PASS**

```
0 issues.
```

(Initial run reported 6 findings — 4 `errcheck` unchecked `Close` returns and 2
`gosec` G304 on user-supplied file paths. All were fixed: deferred `Close`
results are now explicitly discarded with `_ =`, and the two CLI file reads are
annotated `// #nosec G304 -- user-specified file path by design`. A re-run
reported `0 issues`.)

## `gofmt` / `goimports`

Result: **PASS** — `gofmt -l ./cmd ./internal` printed nothing (all formatted);
`./bash/dev.sh` runs `gofmt -w` + `goimports -w` without error.

## `go build ./...`

Result: **PASS** (run via `./bash/dev.sh`).

## `go mod tidy`

Result: **PASS** — no change to `go.mod`/`go.sum` (no new dependencies).

## End-to-end against a real model

Result: **EXECUTED** (this phase) — llama.cpp b10144 (Vulkan build, CPU) +
MiniCPM-V 4.6 Q4_K_M on all four repository images. The pipeline works
(real image → llama-server → MiniCPM-V 4.6 → Go client → parser), but
transcription accuracy is poor. Full results: `08_END_TO_END_TEST.md`;
accuracy: `09_MODEL_ACCURACY.md`; memory: `10_MEMORY_TEST.md`.

Earlier (previous phase): **NOT TESTED** — no `llama-server`/MiniCPM-V 4.6 was
installed, so the image → model → parser path was exercised only with a mocked
transcription (see `cmd/extract/image_test.go`).

## Post-review hardening (all re-validated green)

After an automated review of the diff, three refinements were applied and
re-tested (still `0 issues`, full dev loop green):

1. `internal/vision/client.go` — the chat endpoint is now built from the parsed
   `url.URL` (path appended, query/fragment dropped) so a base URL carrying a
   query/fragment/path cannot produce a malformed endpoint; the response body
   read now detects truncation past 32 MiB and errors instead of silently
   truncating. Added `TestClientEndpointJoinsPath` and
   `TestClientEndpointRejectsNonHTTP`.
2. `cmd/extract/main.go` — `--max-image-mb` now rejects negative and
   overflow-capable values with a usage error instead of silently falling back.
   Added `TestRunImageInvalidMaxMiB`.
3. `README.md` — clarified that `--raw-out` is written on a successful
   transcription, and that `--max-image-mb` (MiB) vs `VISION_MAX_IMAGE_BYTES`
   (bytes) set the same limit.
