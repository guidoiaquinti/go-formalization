# Independent review of `runtime.atomicOffAddr.Clear`

**Verdict: FAITHFUL**

Evidence SHA-256: `ceb16e97da711b00eabd84e51ec29d5424db54e9fa76bc9b05ed67ffe6724e6e`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:180–190`. The sequential operation keeps negative words intact and writes zero otherwise. Literal cases include a nonzero unmarked word and the signed minimum.

On darwin/arm64, the focused Lean build and all 60,512 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked nine native and eighteen Lean literal cases and rejected eighteen alternatives. The amd64 arena offset profile ran through Lean. Concurrent interference and memory ordering are outside the reviewed claim. [Independent control](../../../difftest/runtime/atomic-offaddr/review/main.go)
