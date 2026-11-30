# Independent review of `encoding/json/v2.negateSecNano`

**Verdict: FAITHFUL**

Evidence SHA-256: `a6e34f824325b23e7c25dfe3897e9b29558e8723d8a0f2af36bda3ad8a8d0653`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:698–705`. Negates a normalized timestamp with a one-second carry when the nanosecond field is zero. Nonzero fractions complement within the second. Literal cases cover zero, one, 999999999 and signed seconds limits.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
