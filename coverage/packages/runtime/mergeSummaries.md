# Independent review of `runtime.mergeSummaries`

**Verdict: FAITHFUL**

Evidence SHA-256: `9b02cf663f9e4c4581360936736e6080b0b9d8879bb529e365d56ac6aae0b8a9`

Independent literal rows derive triples from adjacent four-page block bitmaps and exercise a cross-block maximum, prefix extension, suffix extension and reset across a fully used block. Two fully free half-range summaries pack as the whole-range sentinel. An arbitrary tagged singleton clears unused payload bits. An oversized native shift is distinct from shift zero, and a separate subprocess confirms the fatal outcome for an empty slice.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,299 rows, including 299 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal cases passed and rejected nine altered observations.
