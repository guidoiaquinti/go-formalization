# Independent review of `encoding/json/v2.parseFracBase10`

**Verdict: FAITHFUL**

Evidence SHA-256: `83993b798b4e7bf590d457b4d2086147bcf2b085d28db2df6acf04216d51cdcc`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:717–725`. Requires a dot and at least one byte for nonempty input, then delegates the scaled digit parse. Literal cases distinguish a bare dot, short valid input and excess digits followed by a nondigit.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
