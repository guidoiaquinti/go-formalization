# Independent review of `runtime.convTnoptr`

**Verdict: FAITHFUL**

The two-word fixture verifies distinct storage and retention of both words after the input changes. The literal control distinguishes a repeated first word from copying the second word.

Pinned Go 1.27.0 and compiled Lean agreed on 128 boundaries and 60,000 seeded rows at seeds 17, 2718 and 65537 on darwin/arm64 across seven declarations. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/interface-boxing/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/interface-boxing/review`.

Evidence SHA-256: `e4db0289d1b07b6405a75be21b2af0d56373e41602aa928bfdabd7b300f537d1`
