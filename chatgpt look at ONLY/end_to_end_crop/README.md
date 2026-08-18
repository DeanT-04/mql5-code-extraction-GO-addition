# end_to_end_crop — cropped/upscaled model runs

Artifacts of running the real local MiniCPM-V 4.6 Q4_K_M model over the four
screenshots **after** automatic source-region detection + crop + upscale
(default: crop + 2×, 16 px padding), this phase's preprocessing stage.

- `image_N_raw.txt` — the raw model transcription.
- `image_N_parsed.txt` — the deterministic parser's output.
- `image_N_stderr.txt` — crop coordinates, dimensions, and warnings.
- `image_2_scale4_parsed.txt` / `image_2_scale4_stderr.txt` — the same crop at
  4× upscale.

The model is CPU-bound and **not bit-reproducible** run-to-run (image 2 dropped
the `#` in some runs), so `image_2_raw.txt` is one representative run; the
distribution across runs is discussed in `../11_AUTOMATIC_PREPROCESSING.md`.
