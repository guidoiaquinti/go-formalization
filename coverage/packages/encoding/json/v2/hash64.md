# Independent review of `encoding/json/v2.hash64`

**Verdict: FAITHFUL**

Evidence SHA-256: `396e884988a31d3b22f7d38e98f3c0b5d21daf22d289db7e410ccbd8bdb79ee2`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/intern.go:58–88`. Uses distinct low and high input words in order and wraps each rotate and multiplication to 32 bits. Literal native and Lean outputs distinguish swapped words, overflow and an omitted initial state. The disabled avalanche branch is outside the pinned transition.

On pinned darwin/arm64, all 60,336 source comparisons passed (336 boundaries and 60,000 seeded rows with seeds 17, 2718 and 65537). The independent control passed ten Lean literals, ten alternate receipts and its separate native pin and cache checks. [Independent control](../../../../../difftest/encoding/json/v2/intern/review/main.go)
