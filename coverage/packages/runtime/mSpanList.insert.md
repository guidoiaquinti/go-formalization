# Independent review of `runtime.mSpanList.insert`

**Verdict: FAITHFUL**

Evidence SHA-256: `fe1bc889d3c0d71cb4f6140921bade1faa935b92be9e7726c78bd6f2c9859431`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:1875–1891`. Prepending updates the old first span’s previous link and preserves the old tail. A next-only link is sufficient to trigger the exact fatal guard.

On pinned darwin/arm64, the focused Lean build and 30,015 state snapshots plus eight original fatal subprocesses passed. The independent control passed 12 exact Go and Lean cases, including three fatal subprocesses with exact diagnostic lines and exit status 2, and rejected 12 alternatives. Source and destination are distinct. [Independent control](../../../difftest/runtime/span-list/review/main.go)
