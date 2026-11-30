# Independent review of `encoding/json/v2.putStrings`

**Verdict: FAITHFUL**

Evidence SHA-256: `132fb2064d7db9a2b66da16e4f17efc549dc297fc2e8dfca36dc30232baf254f`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal.go:556–562`. At capacity 1024, the native control checks identical retained backing with only the live prefix cleared. At capacity 1025, the recycled holder becomes nil while the previously aliased live and dormant backing stays untouched.

On pinned darwin/arm64, the focused Lean build and 60,420 direct Go and Lean comparisons passed, comprising 420 boundaries and 60,000 rows using seeds 17, 2718 and 65537. Independent native checks passed for warm and cold holder use, precise backing reuse and clearing, and the discard threshold. Seven Lean literal rows rejected seven alternate receipts. The Go pool is isolated and used sequentially. [Independent control](../../../../../difftest/encoding/json/v2/string-pool/review/main.go)
