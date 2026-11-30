# Independent review of `encoding/json/v2.getStrings`

**Verdict: FAITHFUL**

Evidence SHA-256: `0470bb9d3f64f2c80346560e71d89fef6ad3da3cab1e3d5c6362f55a8db99cbb`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal.go:547–554`. The native warm-hit control retains the holder and exact backing when exposing dormant values. A subsequent growth retains the holder, allocates exact new capacity with zeroed strings, and leaves the old backing intact. Cold and warm zero requests distinguish nil from a nonnil empty slice.

On pinned darwin/arm64, the focused Lean build and 60,420 direct Go and Lean comparisons passed, comprising 420 boundaries and 60,000 rows using seeds 17, 2718 and 65537. Independent native checks passed for warm and cold holder use, precise backing reuse and clearing, and the discard threshold. Seven Lean literal rows rejected seven alternate receipts. The Go pool is isolated and used sequentially. [Independent control](../../../../../difftest/encoding/json/v2/string-pool/review/main.go)
