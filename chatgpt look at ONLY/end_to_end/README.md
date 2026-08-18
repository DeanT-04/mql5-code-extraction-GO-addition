# end_to_end — evidence files

These are **real** outputs: `image_N_raw.txt` contains the complete, unmodified
response of MiniCPM-V 4.6 (Q4_K_M, served by llama-server b10144) to each
repository image, captured verbatim via `--raw-out`.

Per image N (1–4):

- `image_N_raw.txt` — the complete model response (REAL MiniCPM-V 4.6 output).
- `image_N_parsed.txt` — stdout from the deterministic parser (`internal/extract`),
  i.e. the tab-separated `property`/`include` records (empty = no directives found).
- `image_N_stderr.txt` — stderr diagnostics (image dimensions + any warnings).

`stub_fixtures/` holds the earlier wire-level **stub** transcriptions (canned
fixtures used to validate the HTTP client before the real model was available);
they are NOT real model output and are kept only for comparison.

See `../08_END_TO_END_TEST.md` for the full results and
`../09_MODEL_ACCURACY.md` for the accuracy assessment.

> Summary: the pipeline works, but MiniCPM-V 4.6 Q4_K_M transcribes `#property`
> poorly (drops/mangles the `#`) on these MetaTrader screenshots — see 09.
