# Independent review of `encoding/json/v2.parsePaddedBase10`

**Verdict: FAITHFUL**

Evidence SHA-256: `02c02d83e29be515137d0b7af9e69d23379682e67415bbb8ef914d174b463369`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:745–762`. Zero-fills omitted places, ignores excess valid digits, and checks any trailing nondigit. A literal failed in-width digit preserves the precise partial value after multiplying for that place.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
