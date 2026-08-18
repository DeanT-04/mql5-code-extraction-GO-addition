# 10 — Memory Test

## Status

**MEASURED** (real `llama-server` + MiniCPM-V 4.6 Q4_K_M, CPU, Windows).

## Configuration at measurement time

| Field | Value |
| --- | --- |
| OS | Windows 11 (build 26200) |
| CPU | AMD Ryzen 7 PRO 3700U (4 cores / 8 threads) |
| GPU | AMD Radeon Vega 10 (2 GB shared) — not used (CPU-only) |
| System RAM | 14,222 MB total |
| Model | MiniCPM-V 4.6 Instruct, `MiniCPM-V-4_6-Q4_K_M.gguf` (529,101,504 B) |
| Projector | `mmproj-model-f16.gguf` (1,108,746,944 B) |
| Context | `-c 4096`, `n_slots = 4` |
| Server flags | `--reasoning off --host 127.0.0.1 --port 8080` |
| Load | 4 images transcribed sequentially, then measured idle |

## Observed memory (PowerShell `Get-Process llama-server`)

| Metric | Value |
| --- | ---: |
| Working set (idle, post-inference) | 1,861 MB |
| **Peak working set** | **1,903 MB** |
| Private (committed) bytes | 3,057 MB |

The server also reported `graphs reused` across requests (vision compute-graph
caching), and `truncated = 0` on every transcription.

## Interpretation vs the 4 GB target

- Peak **working set** ≈ **1.9 GB** — comfortably under 4 GB.
- **Private (committed) bytes** ≈ **3.06 GB** — under 4 GB, but with less
  headroom. On Windows this figure includes reserved address space, so it is a
  conservative "footprint" view; the working set is the pages actually in RAM.

Either way, **the 4 GB target is met** for this model at Q4_K_M with a 4096
context. The weights are ~529 MB + ~1.11 GB projector ≈ 1.6 GB on disk; the
running server holds the quantized weights + F16 projector + KV cache.

## Throughput observed (for reference)

- Vision prompt processing: ~24–30 tokens/s (CPU).
- Decode: ~31 tokens/s (CPU).
- Per image (~862 vision tokens + ~200–350 output tokens): ~38–44 s.

## What was NOT measured

- Swap usage (not instrumented; the machine has ample free RAM for 1.9 GB).
- Memory under concurrent requests (all four were sequential; the tool is
  single-request-per-invocation, so this matches real usage).
- Q8_0 / F16 variants (expected to be larger; see the file-size table below).

## GGUF file sizes (from `openbmb/MiniCPM-V-4.6-gguf`)

| File | Bytes | MB (decimal) |
| --- | ---: | ---: |
| `MiniCPM-V-4_6-Q4_K_S.gguf` | 505,057,984 | 505 |
| `MiniCPM-V-4_6-Q4_0.gguf` | 501,256,896 | 501 |
| `MiniCPM-V-4_6-Q4_K_M.gguf` | 529,101,504 | 529 |
| `MiniCPM-V-4_6-Q8_0.gguf` | 811,591,616 | 812 |
| `MiniCPM-V-4_6-F16.gguf` | 1,516,277,576 | 1,516 |
| `mmproj-model-f16.gguf` (projector) | 1,108,746,944 | 1,109 |
