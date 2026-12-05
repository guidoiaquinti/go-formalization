# Independent review of `time.UnixMicro`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/EpochUnits.lean) · [Comparison](../../../difftest/time/epoch-units/check.go)

Evidence SHA-256: `65fd698fac964d9befcb941abdc6aa2ac04867d24d56004c83117a1e1bac5083`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b555d09c265ff993442dcff969ab1c2e4bb49877c824f15a743aacd7d111712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `330228966b3ebd9553670bf51d97f6a2a4ed12feb538873634d81da5e80be234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da317776fdefd082e27d2bda3aad3c8c33171450dfa6298f723cc29aa59e7b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0307f5ff2412f415c90405c8831ba7880cfb08495622d20a84f536094b2d6d6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1452576a8c3966c9c8eac88a628af64c8c1dbb930c7dc58db497d93b89ded3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea9ffb96ab8c0d66b024bad635ce160a8102afa097f5a8bb809f7f821e5a5204`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720e36c2e2b7f0f8d9848160325b34500246e48a749267650e1c894ebccb1e78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f80875c5ff91d36328402665007242b386036ac5c7b2cb43a0e7c61915ff5a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `300e0be1df914a5668a56c52793c338e1e046083fc0dab55adcb738f3e4e57ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d97241ea627670cabde90835d4d477d34f5a1f7c332962c549179ff959c8e3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1857044b2f35d540fb848f2777fcdf54c298d74f2a72907badbd1ea331d85884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8ed29787b0e04a914bbcc89561f3b5a393e7d56214b7be3641ee3cb26ec116c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f59206cfe4d440d055ed146872f8dc9fc6f45a9c645e426d437f3587cd5e60f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d528a2c1e595ba20dc9c107d91010ccd59002828aa9d5f17433841b97927d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd53ea7a2f216089c7298f26f4b5ae84682a0c8625d0577104cdf8879c58d22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26a60f30b2cc2df397b70ee6200d0ce066b56f5dfe881a0759c273c0333b86b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cf358d347860467323e34e7cf52c4bd9eeb26fe239595d8d611f019b8ea4d92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99cfdb10112173bb60e72a69cf6a99fc4fd96e0b0bfb30e31e18a728718a6486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97b19bcf14fe044acfc01ce298551b2cf1a43868364310bfa6ca5fba44391e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ee6f555f411925f4877b275fd5b78116c03aa5cb122f2b15fe323dbc0357503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c656c2f734535b34ae363c6c4ff7f42eb05c6de239f6357a931f2abb415b9fa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ecc6c9fa3d3b0082372b6c819392a362c8bbdb72fca583f9697b135b0f4454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `231bb645373c31981af911558df1a6b74a0619c6abd4099ba73fbf02e4f73dc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8c9128bdc834d77fad204866229ddbc4af4d87d6b3172641510252ee2cb9390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db1e10c7f1bf22e03e4f19fe33e708d80f8392ee41315a60e4324216103e9c77`.

I reviewed evidence commit `ff84bc7` against pinned Go 1.27.0 `src/time/time.go`. Pinned Go delegates after dividing signed microseconds into seconds and fractional microseconds. The controls cover negative units across zero and the signed endpoints. The native overlay checks raw Local pointer identity.

Pinned Go and Lean agreed on 2,560 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/time/epoch-units`. Five independent native and Lean rows passed with `go run ./difftest/time/epoch-units/review` and detected eleven wrong outcomes across the group. The scoped kernel audit passed. Raw words outside public representable ranges describe the pinned implementation. Lean tracks time words and native comparison observes the exact Local location pointer. [Independent control](../../../difftest/time/epoch-units/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The constructor splits signed microseconds and relies on Unix to normalize a negative fraction. The fixed row immediately before the epoch checks the exact raw words. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,560 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `bf762291960db959523cfff7c242f0d10e87552c679f35313495fa3c4d2863d4`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
