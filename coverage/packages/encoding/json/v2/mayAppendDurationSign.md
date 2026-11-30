# Independent review of `encoding/json/v2.mayAppendDurationSign`

**Verdict: FAITHFUL**

Evidence SHA-256: `96e7d723aa3db4a229154bbc4f17e82db354d71f98e5ac022a11ce8368a25ddd`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:623–630`. Appends a minus for negative values and retains the input prefix otherwise. The literal minimum signed duration produces unsigned magnitude 2^63 without a signed overflow in the observable magnitude.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
