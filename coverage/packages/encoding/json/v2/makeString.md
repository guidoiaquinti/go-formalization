# Independent review of `encoding/json/v2.makeString`

**Verdict: FAITHFUL**

Evidence SHA-256: `4b4e7128d0ac79f56acb3a8c07127f8c2be60975a31f14cfaffdbd1d9d61c76d`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/intern.go:20–55`. Tests the two-, four- and eight-byte edge branches, full-value equality on a shared slot, exact replacement, and cache bypass for short, long and nil-cache inputs. The native control starts with all slots populated and compares both value and backing identity in neighboring untouched slots. It clears source bytes after return to check independence.

On pinned darwin/arm64, all 60,336 source comparisons passed (336 boundaries and 60,000 seeded rows with seeds 17, 2718 and 65537). The independent control passed ten Lean literals, ten alternate receipts and its separate native pin and cache checks. [Independent control](../../../../../difftest/encoding/json/v2/intern/review/main.go)
