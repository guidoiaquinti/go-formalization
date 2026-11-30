# Independent review of `encoding/json/v2.appendFracBase10`

**Verdict: FAITHFUL**

Evidence SHA-256: `9017810c02e5a4fb8af2078227c18a7e0f2dfed919a43169988de4dc9a30fab6`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:708–714`. Adds a decimal point for a nonzero numerator and trims trailing zero digits. Literal rows preserve required leading fraction zeros and keep an existing trailing prefix zero when numerator is zero.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
