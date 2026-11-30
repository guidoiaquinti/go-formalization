# Independent review of `encoding/json/v2.mayApplyDurationSign`

**Verdict: FAITHFUL**

Evidence SHA-256: `9cef1bdf1fde0f0e69c6dfc58c89617acefca79fb874e9537d994baa267296a3`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:632–638`. Converts the unsigned input to the pinned signed word, then applies its sign with modular wrap. The 2^63 and all-bits-set fixtures distinguish cast and sign order effects.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
