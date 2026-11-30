# Independent review of `encoding/json/v2.appendPaddedBase10`

**Verdict: FAITHFUL**

Evidence SHA-256: `3d0cc1cb15fa31200dcf16d14941e111461ae0e50bbd481231431d0533d17de9`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:729–741`. Appends exact decimal digits padded to the scale width, even when the prefix includes NUL. The controls distinguish a value below the highest place, zero width and a nineteen-digit scale.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
