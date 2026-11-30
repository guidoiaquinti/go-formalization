# Independent review of `encoding/json/v2.bytesCutByte`

**Verdict: FAITHFUL**

Evidence SHA-256: `f58c2481c0a570b5a3c8e567a770cf77b5e1df5b2c93b02db0df496ef33a8d40`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:778–787`. Cuts at the first matching byte and optionally keeps it in the suffix. Literal controls distinguish absent nil suffix, present empty suffix and retaining a matched delimiter.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
