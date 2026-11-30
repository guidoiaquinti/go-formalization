# Independent review of `encoding/json/v2.stringOrNumberKind`

**Verdict: FAITHFUL**

Evidence SHA-256: `cdcdde1148013937245291e859c98661a34696220dc432f0881bdea109b1e8fc`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_default.go:1994–2000`. Returns the quote byte for string mode and the ASCII zero digit tag for number mode. Both answers are checked directly, including an input where the map-key classifier independently returns false.

On darwin/arm64, the focused Lean build and all 60,256 native and Lean rows passed using seeds 17, 2718 and 65537. Ten independent literal cases rejected ten alternatives. [Independent control](../../../../../difftest/encoding/json/v2/kinds/review/main.go)
